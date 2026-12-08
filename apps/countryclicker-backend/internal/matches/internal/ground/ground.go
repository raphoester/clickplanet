// Package ground is a board's ground as a match plays it: each tile's neighbours, the bridges across the sea, and the
// capitals. The lattice, the runs and the geography are ClickPlanet's (planet's clicks and embedded_board), copied.
package ground

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
)

// Tile is a wire id: a tile's index on the board, plus one.
type Tile uint32

// Flag is a country code, lower case.
type Flag string

type Ground struct {
	name      string
	geography *Geography
	// Each tile's ends of a bridge, by index: tile-1.
	bridges  [][]Tile
	capitals map[Flag]Tile
	// The mean arc between touching tiles, measured at load: a bomb's rings are counted in it.
	spacing float64
}

// Radius is the arc a bomb of rings clears around the tile it hits: rings × the board's spacing, as ClickPlanet's.
func (g *Ground) Radius(rings float64) float64 {
	return rings * g.spacing
}

// Blast is every tile within radius of arc of tile: a true circle, not rings of neighbours, so it crosses the sea.
func (g *Ground) Blast(tile Tile, radius float64) []Tile {
	centre, ok := g.geography.Position(uint32(tile))
	if !ok {
		return nil
	}
	within := g.geography.Within(centre, radius)
	tiles := make([]Tile, len(within))
	for i, id := range within {
		tiles[i] = Tile(id)
	}
	return tiles
}

const (
	// ClickPlanet's Capital Siege seeds each capital with 50 shields on siege-1's 27,259 tiles.
	siegeShields = 50
	siegeTiles   = 27259
	// The ground a bomb clears, in km: what 3 rings cleared on the first ~190 km board.
	blastKm = 600
)

// CapitalShields is the shields each capital starts with: Capital Siege's, scaled by the board's tiles, rounded up.
func (g *Ground) CapitalShields() int {
	return int(math.Ceil(float64(siegeShields) * float64(g.Tiles()) / siegeTiles))
}

// BombRings is a bomb's radius in rings of the board's spacing (ClickPlanet's charges.bomb.rings), so that a blast
// clears about the same ground on every board.
func (g *Ground) BombRings() float64 {
	return max(1, math.Round(blastKm/(g.spacing*EarthKm)))
}

func (g *Ground) Name() string {
	return g.name
}

func (g *Ground) Tiles() uint32 {
	return g.geography.Stats().Tiles
}

// Touching is every tile a take from tile can reach: its neighbours, and the other end of each bridge it ends.
func (g *Ground) Touching(tile Tile) []Tile {
	neighbours := g.geography.Neighbours(uint32(tile))
	touching := make([]Tile, 0, len(neighbours)+len(g.bridges[tile-1]))
	for _, neighbour := range neighbours {
		touching = append(touching, Tile(neighbour))
	}
	return append(touching, g.bridges[tile-1]...)
}

// EarthKm is the Earth's mean radius.
const EarthKm = 6371

// Apart is the great-circle distance between two tiles, in km.
func (g *Ground) Apart(a, b Tile) float64 {
	pa, _ := g.geography.Position(uint32(a))
	pb, _ := g.geography.Position(uint32(b))
	cross := Vec3{X: pa.Y*pb.Z - pa.Z*pb.Y, Y: pa.Z*pb.X - pa.X*pb.Z, Z: pa.X*pb.Y - pa.Y*pb.X}
	dot := pa.X*pb.X + pa.Y*pb.Y + pa.Z*pb.Z
	return EarthKm * math.Atan2(math.Sqrt(cross.X*cross.X+cross.Y*cross.Y+cross.Z*cross.Z), dot)
}

// Capital is the flag's capital: none for a flag with no ground on the board.
func (g *Ground) Capital(flag Flag) (Tile, bool) {
	tile, ok := g.capitals[flag]
	return tile, ok
}

// Flags is every flag with a capital on the board, in order.
func (g *Ground) Flags() []Flag {
	flags := make([]Flag, 0, len(g.capitals))
	for flag := range g.capitals {
		flags = append(flags, flag)
	}
	slices.Sort(flags)
	return flags
}

func (g *Ground) Valid(tile Tile) bool {
	return tile >= 1 && uint32(tile) <= g.Tiles()
}

// Load builds the board's ground, refusing files that do not rebuild the manifest's tiles.
func Load(board cpboards.Board) (*Ground, error) {
	positions, tileOf, err := tilesOf(board)
	if err != nil {
		return nil, err
	}
	geography, err := NewGeography(positions, latticeEdges(board.Manifest.Lattice.Cols, tileOf))
	if err != nil {
		return nil, fmt.Errorf("failed to build the geography of board %s: %w", board.Manifest.Name, err)
	}
	bridges, err := loadBridges(board)
	if err != nil {
		return nil, err
	}
	capitals, err := loadCapitals(board)
	if err != nil {
		return nil, err
	}
	return &Ground{
		name: board.Manifest.Name, geography: geography, bridges: bridges, capitals: capitals, spacing: geography.Spacing(),
	}, nil
}

func loadBridges(board cpboards.Board) ([][]Tile, error) {
	asset := board.Manifest.Files.Bridges
	blob, err := board.File(asset)
	if err != nil {
		return nil, err //nolint:wrapcheck // the board names the file.
	}
	var file struct {
		Tiles   uint32      `json:"tiles"`
		Bridges [][2]uint32 `json:"bridges"`
	}
	if err := json.Unmarshal(blob, &file); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", asset, err)
	}
	if err := checkTiles(board, asset, file.Tiles); err != nil {
		return nil, err
	}
	ends := make([][]Tile, file.Tiles)
	for _, bridge := range file.Bridges {
		a, b := bridge[0], bridge[1]
		if a == 0 || b == 0 || a > file.Tiles || b > file.Tiles || a == b {
			return nil, fmt.Errorf("%s holds a bridge %d-%d off the board", asset, a, b)
		}
		ends[a-1] = append(ends[a-1], Tile(b))
		ends[b-1] = append(ends[b-1], Tile(a))
	}
	return ends, nil
}

func loadCapitals(board cpboards.Board) (map[Flag]Tile, error) {
	asset := board.Manifest.Files.Capitals
	blob, err := board.File(asset)
	if err != nil {
		return nil, err //nolint:wrapcheck // the board names the file.
	}
	var file struct {
		Tiles    uint32            `json:"tiles"`
		Capitals map[string]uint32 `json:"capitals"`
	}
	if err := json.Unmarshal(blob, &file); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", asset, err)
	}
	if err := checkTiles(board, asset, file.Tiles); err != nil {
		return nil, err
	}
	capitals := make(map[Flag]Tile, len(file.Capitals))
	for flag, tile := range file.Capitals {
		if tile == 0 || tile > file.Tiles {
			return nil, fmt.Errorf("%s puts %s's capital on tile %d, off the board", asset, flag, tile)
		}
		capitals[Flag(flag)] = Tile(tile)
	}
	return capitals, nil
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
			shape.corners[corner] = Vec3{X: at[0], Y: at[1], Z: at[2]}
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

// A file of the board that holds another tile count than its manifest is another board's.
func checkTiles(board cpboards.Board, asset string, tiles uint32) error {
	if tiles != board.Manifest.Tiles {
		return fmt.Errorf("%s holds %d tiles but %s says %d: a file of another board", asset, tiles, board.Asset,
			board.Manifest.Tiles)
	}
	return nil
}

// tilesOf rebuilds the board's positions from its runs, in tile order, and each lattice point's tile: 0 at sea.
func tilesOf(board cpboards.Board) ([]float32, []uint32, error) {
	manifest := board.Manifest
	blob, err := board.File(manifest.Files.Runs)
	if err != nil {
		return nil, nil, err //nolint:wrapcheck // the board names the file.
	}
	shape, err := shapeOf(manifest)
	if err != nil {
		return nil, nil, err
	}
	cols := shape.cols
	runs, err := decodeRuns(blob, latticeSize(cols))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to decode %s: %w", manifest.Files.Runs, err)
	}

	isTile := make([]bool, latticeSize(cols))
	for _, run := range runs {
		for id := run.first; id <= run.last; id++ {
			isTile[id] = true
		}
	}

	tileOf := make([]uint32, len(isTile))
	positions := make([]float32, 0, int(manifest.Tiles)*3)
	tile := uint32(0)
	// A tile's id is its rank among the tiles in the board's order, plus one: wire tile ids are 1-based.
	shape.walk(func(face, i, j int, id canonicalID) {
		if !isTile[id] {
			return
		}
		tile++
		tileOf[id] = tile
		position := shape.position(face, i, j)
		positions = append(positions, position[0], position[1], position[2])
	})
	if err := checkTiles(board, manifest.Files.Runs, tile); err != nil {
		return nil, nil, err
	}

	if hash := positionsHash(positions); hash != manifest.PositionsHash {
		return nil, nil, fmt.Errorf("%s rebuilds positions that hash to %08x, %s says %08x: they are not the page's",
			manifest.Files.Runs, hash, board.Asset, manifest.PositionsHash)
	}

	return positions, tileOf, nil
}

// latticeEdges are the ±1 exchanges of (face, i, j) between two tiles, each found from both ends.
func latticeEdges(cols int, tileOf []uint32) []Edge {
	ids := latticeFaceIDs(cols)
	edges := make([]Edge, 0, 6*len(tileOf))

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
						edges = append(edges, Edge{From: from, To: to})
					}
				}
			}
		}
	}

	return edges
}
