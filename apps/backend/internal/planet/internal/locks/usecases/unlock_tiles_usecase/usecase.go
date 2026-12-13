package unlock_tiles_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
)

type Tiles interface {
	During(write func(on clicks.Stage))
	Unlock(lock clicks.LockID) ([]uint32, error)
	Flush(ctx context.Context) error
}

type UseCase struct {
	Desk  locks.Desk
	Tiles Tiles
}

func (u UseCase) Execute(ctx context.Context, id locks.ID) error {
	return u.Desk.Hold(func() error { //nolint:wrapcheck // the steps name it.
		lock, found, err := u.Desk.Store.Lock(ctx, id)
		if err != nil {
			return fmt.Errorf("could not read lock %s: %w", id, err)
		}
		if found && lock.CheckOpen() != nil {
			return nil
		}
		freed := locks.FreedUnseen(id, u.Desk.Clock.Now())
		if found {
			freed = lock.Freed(u.Desk.Clock.Now())
		}
		u.Tiles.During(func(clicks.Stage) {
			err = u.unlock(ctx, id)
		})
		if err != nil {
			return err
		}
		if err := u.Desk.Store.Save(ctx, freed); err != nil {
			return fmt.Errorf("could not keep lock %s freed: %w", id, err)
		}
		return nil
	})
}

func (u UseCase) unlock(ctx context.Context, id locks.ID) error {
	if _, err := u.Tiles.Unlock(id); err != nil {
		return fmt.Errorf("could not unlock the tiles: %w", err)
	}
	if err := u.Tiles.Flush(ctx); err != nil {
		return fmt.Errorf("could not keep the unlocked tiles: %w", err)
	}
	return nil
}
