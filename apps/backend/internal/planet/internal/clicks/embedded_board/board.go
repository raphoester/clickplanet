package embedded_board

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
)

var errNoBoard = errors.New("this process carries no board")

// Registry is every board this process carries (cpboards.Files): each one's manifest read and checked at boot (Load),
// and its ground (geography, borders, bridges and capitals) built the first time something needs it, about 57 bytes a
// tile.
type Registry struct {
	files fs.FS
	// The carry-overs between two boards (mapdata.Carries).
	carries fs.FS
	boards  []*heldBoard
	// Each carry-over read, by its two boards.
	carried    sync.Mutex
	carryovers map[[2]clicks.BoardName]clicks.Carryover
	flags      func(country string) bool
	shipped    bool
	logger     *slog.Logger
}

type heldBoard struct {
	board  cpboards.Board
	once   sync.Once
	ground *clicks.Ground
	err    error
}

// New is a registry of the boards in files, read by Load, and of the carry-overs between them in carries. flags is
// whether a player can play for a country: the capitals of the others are dropped.
func New(files fs.FS, carries fs.FS, flags func(country string) bool, logger *slog.Logger) *Registry {
	return &Registry{files: files, carries: carries, flags: flags, logger: logger}
}

// Load reads every board's manifest, refusing no board, and a board whose manifest names a lattice this build cannot
// walk: a tile order it does not know, a warp or corners that are not numbers.
func (r *Registry) Load() error {
	boards, err := cpboards.Boards(r.files)
	if err != nil {
		return fmt.Errorf("failed to read the boards carried: %w", err)
	}
	if len(boards) == 0 {
		return errNoBoard
	}
	held := make([]*heldBoard, 0, len(boards))
	for _, board := range boards {
		if err := embedded.CheckLattice(board.Manifest); err != nil {
			return fmt.Errorf("%s/%s: %w", board.Manifest.Name, board.Asset, err)
		}
		held = append(held, &heldBoard{board: board})
	}
	r.boards = held
	return nil
}

// Carried is every board this process carries, as its files name it: its directory, and the hash of its positions in
// tile order (the manifest's positionsHash, which Ground checks the rebuilt positions against). Planet's row of each
// names the same hash, or the boot refuses it.
func (r *Registry) Carried() []eras.Carried {
	carried := make([]eras.Carried, len(r.boards))
	for i, held := range r.boards {
		carried[i] = eras.Carried{Name: clicks.BoardName(held.board.Manifest.Name), Hash: held.board.Hash()}
	}
	return carried
}

// Ground is the ground of the board of that name, built the first time it is asked for and kept: refused for a board
// this process does not carry, and for files that do not rebuild the manifest's tiles.
func (r *Registry) Ground(name clicks.BoardName) (*clicks.Ground, error) {
	for _, held := range r.boards {
		if held.board.Manifest.Name == string(name) {
			if r.shipped {
				g, err := embedded.ShippedWithLogger(name, r.logger)
				if err != nil {
					return nil, fmt.Errorf("load board %s: %w", name, err)
				}
				return g, nil
			}
			held.once.Do(func() { held.ground, held.err = embedded.Load(held.board, r.flags, r.logger) })
			return held.ground, held.err
		}
	}
	return nil, fmt.Errorf("%w: %s", eras.ErrNotCarried, name)
}

// BuiltIn uses the same immutable data as other consumers of the shipped world.
func BuiltIn(carries fs.FS, logger *slog.Logger) *Registry {
	registry := New(cpboards.Files(), carries, cpflags.IsBuiltIn, logger)
	registry.shipped = true
	return registry
}
