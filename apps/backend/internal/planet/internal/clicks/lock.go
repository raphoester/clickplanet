package clicks

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type LockID uuid.UUID

var NoLock LockID

func (l LockID) String() string { return uuid.UUID(l).String() }

type TransferID uuid.UUID

func (t TransferID) String() string { return uuid.UUID(t).String() }

var (
	ErrLocked        = errors.New("the tile is locked: only an unlock or a transfer of its lock changes it")
	ErrLocksOffMap   = errors.New("tiles are locked on the world's map alone, and it does not play")
	ErrOtherBoard    = errors.New("the tile ids name tiles of another board than the one the world plays")
	ErrNotHeld       = errors.New("a tile is not held by the account that locks it")
	ErrLockedAgain   = errors.New("a tile is already locked")
	ErrLockHeld      = errors.New("the lock already holds other tiles")
	ErrNotInLocks    = errors.New("a transferred tile is in none of the given locks")
	ErrTransferTwice = errors.New("a tile is transferred twice")
	ErrNoPlace       = errors.New("a tile has no place on the board")
)

type Locking struct {
	Lock  LockID
	Tiles []uint32
}

type Unlocking struct {
	Lock  LockID
	Tiles []uint32
}

type Transferred struct {
	Transfer TransferID
	Freed    []uint32
}

type Handover struct {
	Tile    uint32
	To      cpsession.AccountID
	Country string
}

type Given struct {
	From    cpsession.AccountID
	To      cpsession.AccountID
	Country string
	Tiles   []Recolored
}

type CommitTransfer func(ctx context.Context, on Stage, given []Given, save func(context.Context) error) error

func NearestFirst(positions Positions, near uint32, tiles []uint32) ([]uint32, error) {
	centre, ok := positions.Position(near)
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrTileOutOfRange, near)
	}
	type distance struct {
		tile  uint32
		along float64
	}
	distances := make([]distance, len(tiles))
	for i, tile := range tiles {
		at, ok := positions.Position(tile)
		if !ok {
			return nil, fmt.Errorf("%w: %d", ErrNoPlace, tile)
		}
		distances[i] = distance{tile: tile, along: at.X*centre.X + at.Y*centre.Y + at.Z*centre.Z}
	}
	slices.SortFunc(distances, func(a, b distance) int {
		if c := cmp.Compare(b.along, a.along); c != 0 {
			return c
		}
		return cmp.Compare(a.tile, b.tile)
	})
	sorted := make([]uint32, len(distances))
	for i, d := range distances {
		sorted[i] = d.tile
	}
	return sorted, nil
}
