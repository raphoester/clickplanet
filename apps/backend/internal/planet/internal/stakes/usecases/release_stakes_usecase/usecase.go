package release_stakes_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
)

type Tiles interface {
	During(write func(on clicks.Stage))
	Unstake(stake clicks.StakeID) ([]uint32, error)
	Flush(ctx context.Context) error
}

type UseCase struct {
	Desk  stakes.Desk
	Tiles Tiles
}

func (u UseCase) Execute(ctx context.Context, id stakes.ID) error {
	return u.Desk.Hold(ctx, id, func(stake stakes.Stake) error { //nolint:wrapcheck // the desk names it.
		if stake.TakeSnapshot().State == stakes.Released {
			return nil
		}
		released, err := stake.Released(u.Desk.Clock.Now())
		if err != nil {
			return err //nolint:wrapcheck // the stake names it.
		}
		u.Tiles.During(func(clicks.Stage) {
			err = u.release(ctx, released)
		})
		return err
	})
}

func (u UseCase) release(ctx context.Context, released stakes.Stake) error {
	if _, err := u.Tiles.Unstake(released.TakeSnapshot().ID); err != nil {
		return fmt.Errorf("could not release the tiles: %w", err)
	}
	if err := u.Tiles.Flush(ctx); err != nil {
		return fmt.Errorf("could not keep the released tiles: %w", err)
	}
	return u.Desk.Keep(ctx, released) //nolint:wrapcheck // the desk names it.
}
