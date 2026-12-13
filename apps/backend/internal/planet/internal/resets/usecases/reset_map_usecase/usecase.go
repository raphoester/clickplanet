package reset_map_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Tiles interface {
	Wipe(ctx context.Context, keep func(ctx context.Context) (bool, error)) (bool, error)
}

type Executor interface {
	// Execute is true when the map was wiped: a reset kept already wipes nothing.
	Execute(ctx context.Context, reset resets.Reset) (bool, error)
}

func New(tiles Tiles, kept resets.Store, stakes stakes.Store, clock cptime.Clock) *UseCase {
	return &UseCase{tiles: tiles, kept: kept, stakes: stakes, clock: clock}
}

// UseCase wipes the map once per reset, keeping the reset in the wipe's transaction.
type UseCase struct {
	tiles  Tiles
	kept   resets.Store
	stakes stakes.Store
	clock  cptime.Clock
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context, reset resets.Reset) (bool, error) {
	return u.tiles.Wipe(ctx, func(ctx context.Context) (bool, error) { //nolint:wrapcheck // the storage names it.
		wiped, err := u.kept.Keep(ctx, reset)
		if err != nil || !wiped {
			return wiped, err //nolint:wrapcheck // the store names it.
		}
		return true, u.void(ctx)
	})
}

func (u *UseCase) void(ctx context.Context) error {
	open, err := u.stakes.Open(ctx)
	if err != nil {
		return fmt.Errorf("could not read the open stakes: %w", err)
	}
	voided := make([]stakes.Stake, len(open))
	for i, stake := range open {
		voided[i] = stake.Voided(u.clock.Now())
	}
	if err := u.stakes.Save(ctx, voided...); err != nil {
		return fmt.Errorf("could not void the open stakes: %w", err)
	}
	return nil
}
