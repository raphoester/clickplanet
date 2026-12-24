package lock_tiles_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
)

type Tiles interface {
	During(write func(on clicks.Stage))
	LockForCountry(lock clicks.LockID, holder locks.AccountID, board clicks.BoardName, tiles []uint32, country string) error
	Flush(ctx context.Context) error
}

type In struct {
	Country string
	Lock    locks.ID
	Holder  locks.AccountID
	Board   clicks.BoardName
	Tiles   []uint32
}

type UseCase struct {
	Desk  locks.Desk
	Tiles Tiles
}

func (u UseCase) Execute(ctx context.Context, in In) error {
	if err := locks.CheckTiles(in.Tiles); err != nil {
		return err //nolint:wrapcheck // the rule names it.
	}
	return u.Desk.Hold(func() error { //nolint:wrapcheck // the steps name it.
		lock, found, err := u.Desk.Store.Lock(ctx, in.Lock)
		if err != nil {
			return fmt.Errorf("could not read lock %s: %w", in.Lock, err)
		}
		if found {
			if err := lock.CheckTake(in.Holder); err != nil {
				return err //nolint:wrapcheck // the lock names it.
			}
		} else {
			lock = locks.Taken(in.Lock, in.Holder, u.Desk.Clock.Now())
		}
		u.Tiles.During(func(clicks.Stage) {
			err = u.lock(ctx, in)
		})
		if err != nil {
			return err
		}
		if err := u.Desk.Store.Save(ctx, lock); err != nil {
			return fmt.Errorf("could not keep lock %s: %w", in.Lock, err)
		}
		return nil
	})
}

func (u UseCase) lock(ctx context.Context, in In) error {
	if err := u.Tiles.LockForCountry(in.Lock, in.Holder, in.Board, in.Tiles, in.Country); err != nil {
		return fmt.Errorf("could not lock the tiles: %w", err)
	}
	if err := u.Tiles.Flush(ctx); err != nil {
		return fmt.Errorf("could not keep the locked tiles: %w", err)
	}
	return nil
}
