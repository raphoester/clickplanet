// Package embedded reads immutable board assets. The game and other modules
// share the built-in boards, including the large adjacency and coast indexes.
package embedded

import (
	"fmt"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
)

// Each name has one loader. Do the heavy work outside the registry lock
// so a rehearsal on another board cannot delay a live map read.
type loader func() (*cpterrain.Ground, error)

var shipped = struct {
	sync.Mutex
	boards map[cpterrain.BoardName]loader
}{boards: make(map[cpterrain.BoardName]loader)}

func Shipped(name cpterrain.BoardName) (*cpterrain.Ground, error) {
	return ShippedWithLogger(name, slog.Default())
}

func ShippedWithLogger(name cpterrain.BoardName, logger *slog.Logger) (*cpterrain.Ground, error) {
	shipped.Lock()
	load := shipped.boards[name]
	if load == nil {
		load = sync.OnceValues(func() (*cpterrain.Ground, error) {
			board, err := cpboards.Named(cpboards.Files(), string(name))
			if err != nil {
				return nil, fmt.Errorf("read shipped board: %w", err)
			}
			return Load(board, cpflags.IsBuiltIn, logger)
		})
		shipped.boards[name] = load
	}
	shipped.Unlock()
	return load()
}

func CheckLattice(m cpboards.Manifest) error {
	_, err := shapeOf(m)
	return err
}

// shapeOf is the lattice the manifest describes: its cols, its warp and rotated corners (three's when it has none) and
// its tile order.
func shapeOf(m cpboards.Manifest) (latticeShape, error) {
	lattice := m.Lattice
	if lattice.Cols < 2 {
		return latticeShape{}, fmt.Errorf("a lattice of %d cols", lattice.Cols)
	}
	if lattice.Order != threesOrder && lattice.Order != canonicalOrder {
		return latticeShape{}, fmt.Errorf("tile order %q is no lattice's", lattice.Order)
	}
	shape := latticeShape{
		cols:    lattice.Cols,
		corners: icosahedronCorners,
		threes:  lattice.Warp == nil && lattice.Corners == nil,
		order:   lattice.Order,
	}
	if warp := lattice.Warp; warp != nil {
		if !finite(warp.A, warp.B, warp.C) {
			return latticeShape{}, fmt.Errorf("a warp of %v, %v, %v", warp.A, warp.B, warp.C)
		}
		shape.warp = &latticeWarp{a: warp.A, b: warp.B, c: warp.C}
	}
	if lattice.Corners != nil {
		if len(lattice.Corners) != cornerCount*3 || !finite(lattice.Corners...) {
			return latticeShape{}, fmt.Errorf("corners of %d numbers, not %d finite ones", len(lattice.Corners), cornerCount*3)
		}
		for corner := range cornerCount {
			at := lattice.Corners[corner*3 : corner*3+3]
			shape.corners[corner] = cpterrain.Vec3{X: at[0], Y: at[1], Z: at[2]}
		}
	}
	return shape, nil
}

func finite(numbers ...float64) bool {
	for _, number := range numbers {
		if math.IsNaN(number) || math.IsInf(number, 0) {
			return false
		}
	}
	return true
}

func Load(board cpboards.Board, flags func(string) bool, logger *slog.Logger) (*cpterrain.Ground, error) {
	started := time.Now()
	name := board.Manifest.Name

	geography, sea, err := loadGeography(board)
	if err != nil {
		return nil, fmt.Errorf("failed to load the geography of board %s: %w", name, err)
	}
	borders, err := loadBorders(board)
	if err != nil {
		return nil, fmt.Errorf("failed to load the borders of board %s: %w", name, err)
	}
	bridges, err := loadBridges(board)
	if err != nil {
		return nil, fmt.Errorf("failed to load the bridges of board %s: %w", name, err)
	}
	capitals, err := loadCapitals(board, borders)
	if err != nil {
		return nil, fmt.Errorf("failed to load the capitals of board %s: %w", name, err)
	}
	capitals = capitals.Flags(flags)
	provinces, err := loadProvinces(board, borders)
	if err != nil {
		return nil, fmt.Errorf("failed to load the provinces of board %s: %w", name, err)
	}
	ground, err := cpterrain.NewGround(cpterrain.BoardName(name), geography, borders, bridges, capitals, provinces, sea)
	if err != nil {
		return nil, fmt.Errorf("failed to build the ground of board %s: %w", name, err)
	}

	stats := geography.Stats()
	logger.Info("board loaded",
		slog.String("board", name),
		slog.String("asset", board.Asset),
		slog.Int("tiles", int(stats.Tiles)),
		slog.Int("edges", int(stats.Edges)),
		slog.Any("degrees", stats.Degrees),
		slog.String("borders", board.Manifest.Files.Borders),
		slog.Int("bridges", bridges.Count()),
		slog.Int("capitals", len(capitals.All())),
		slog.String("provinces", ground.Provinces().Asset()),
		slog.Int("provinceCount", ground.Provinces().Count()),
		slog.Any("took", time.Since(started).Round(time.Millisecond)),
	)

	return ground, nil
}

// A file of the board that holds another tile count than its manifest is another board's.
func checkTiles(board cpboards.Board, asset string, tiles uint32) error {
	if tiles != board.Manifest.Tiles {
		return fmt.Errorf("%s holds %d tiles but %s says %d: a file of another board", asset, tiles, board.Asset,
			board.Manifest.Tiles)
	}
	return nil
}

func loadGeography(board cpboards.Board) (*cpterrain.Geography, *sea, error) {
	positions, tileOf, points, err := tilesOf(board)
	if err != nil {
		return nil, nil, err
	}
	geography, err := cpterrain.NewGeography(positions, latticeEdges(board.Manifest.Lattice.Cols, tileOf))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to build the geography: %w", err)
	}
	shape, err := shapeOf(board.Manifest)
	if err != nil {
		return nil, nil, err
	}
	return geography, newSea(shape, geography, points), nil
}

// tilesOf rebuilds the board's positions from its runs, in tile order, each lattice point's tile (0 at sea), and each
// tile's lattice point.
func tilesOf(board cpboards.Board) ([]float32, []uint32, []int32, error) {
	manifest := board.Manifest
	blob, err := board.File(manifest.Files.Runs)
	if err != nil {
		return nil, nil, nil, err //nolint:wrapcheck // the board names the file.
	}
	shape, err := shapeOf(manifest)
	if err != nil {
		return nil, nil, nil, err
	}
	cols := shape.cols
	runs, err := decodeRuns(blob, latticeSize(cols))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to decode %s: %w", manifest.Files.Runs, err)
	}

	isTile := make([]bool, latticeSize(cols))
	for _, run := range runs {
		for id := run.first; id <= run.last; id++ {
			isTile[id] = true
		}
	}

	tileOf := make([]uint32, len(isTile))
	points := make([]int32, 0, int(manifest.Tiles))
	positions := make([]float32, 0, int(manifest.Tiles)*3)
	tile := uint32(0)
	// A tile's id is its rank among the tiles in the board's order, plus one: wire tile ids are 1-based.
	shape.walk(func(face, i, j int, id canonicalID) {
		if !isTile[id] {
			return
		}
		tile++
		tileOf[id] = tile
		points = append(points, int32(id)) //nolint:gosec // a lattice's points fit an int32.
		position := shape.position(face, i, j)
		positions = append(positions, position[0], position[1], position[2])
	})
	if err := checkTiles(board, manifest.Files.Runs, tile); err != nil {
		return nil, nil, nil, err
	}

	if hash := positionsHash(positions); hash != manifest.PositionsHash {
		return nil, nil, nil, fmt.Errorf("%s rebuilds positions that hash to %08x, %s says %08x: they are not the page's",
			manifest.Files.Runs, hash, board.Asset, manifest.PositionsHash)
	}

	return positions, tileOf, points, nil
}

// latticeEdges are the ±1 exchanges of (face, i, j) between two tiles, each found from both ends.
func latticeEdges(cols int, tileOf []uint32) []cpterrain.Edge {
	ids := latticeFaceIDs(cols)
	edges := make([]cpterrain.Edge, 0, 2<<20)

	for face := range faceCount {
		for i := 0; i <= cols; i++ {
			for j := 0; j <= cols-i; j++ {
				from := tileOf[ids[face].of(cols, i, j)]
				if from == 0 {
					continue
				}

				for _, move := range latticeMoves {
					ni, nj := i+move[0], j+move[1]
					if ni < 0 || nj < 0 || ni+nj > cols {
						continue
					}
					if to := tileOf[ids[face].of(cols, ni, nj)]; to != 0 {
						edges = append(edges, cpterrain.Edge{From: from, To: to})
					}
				}
			}
		}
	}

	return edges
}
