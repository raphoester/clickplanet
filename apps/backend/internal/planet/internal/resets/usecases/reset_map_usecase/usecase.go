package reset_map_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Tiles interface {
	Wipe(ctx context.Context, keep func(ctx context.Context) (bool, error)) (bool, error)
}

type Executor interface {
	// Execute is true when the map was wiped: a reset kept already wipes nothing.
	Execute(ctx context.Context, reset resets.Reset) (bool, error)
}

func New(tiles Tiles, kept resets.Store, locks locks.Store, clock cptime.Clock) *UseCase {
	return &UseCase{tiles: tiles, kept: kept, locks: locks, clock: clock}
}

// UseCase wipes the map once per reset, keeping the reset in the wipe's transaction.
type UseCase struct {
	tiles Tiles
	kept  resets.Store
	locks locks.Store
	clock cptime.Clock
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context, reset resets.Reset) (bool, error) {
	return u.tiles.Wipe(ctx, func(ctx context.Context) (bool, error) { //nolint:wrapcheck // the storage names it.
		wiped, err := u.kept.Keep(ctx, reset)
		if err != nil || !wiped {
			return wiped, err //nolint:wrapcheck // the store names it.
		}
		return true, u.free(ctx)
	})
}

func (u *UseCase) free(ctx context.Context) error {
	open, err := u.locks.Open(ctx)
	if err != nil {
		return fmt.Errorf("could not read the open locks: %w", err)
	}
	freed := make([]locks.Lock, len(open))
	for i, lock := range open {
		freed[i] = lock.Freed(u.clock.Now())
	}
	if err := u.locks.Save(ctx, freed...); err != nil {
		return fmt.Errorf("could not free the open locks: %w", err)
	}
	return nil
}
