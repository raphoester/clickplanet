package run_revert_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/revert_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	Next(ctx context.Context) (reverts.ID, bool, error)
	Change(ctx context.Context, id reverts.ID, change func(reverts.Revert) (reverts.Revert, error)) error
}

type Map interface {
	Stage() clicks.Stage
}

type Reverter interface {
	Execute(ctx context.Context, in revert_player_usecase.In) (revert_player_usecase.Out, error)
}

type Executor interface {
	Execute(ctx context.Context) (reverts.Revert, bool, error)
}

// The end of a revert is kept past the server's stop, so the next boot knows to run it again.
const endTimeout = 10 * time.Second

func New(store Store, tiles Map, reverter Reverter, clock cptime.Clock) *UseCase {
	return &UseCase{store: store, tiles: tiles, reverter: reverter, clock: clock}
}

// UseCase runs the oldest revert that has not ended, while the world's map plays, and keeps how it ended. Stopped by
// the server, or by an arena that opened as it ran, it waits again: it gives back the rest when it runs again.
type UseCase struct {
	store    Store
	tiles    Map
	reverter Reverter
	clock    cptime.Clock
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context) (reverts.Revert, bool, error) {
	if u.tiles.Stage().Map != clicks.World {
		return reverts.Revert{}, false, nil
	}
	id, found, err := u.store.Next(ctx)
	if err != nil || !found {
		return reverts.Revert{}, false, err //nolint:wrapcheck // the store names the read.
	}

	var taken reverts.Revert
	if err := u.store.Change(ctx, id, func(revert reverts.Revert) (reverts.Revert, error) {
		var err error
		taken, err = revert.Taken(u.clock.Now())
		return taken, err //nolint:wrapcheck // named by the caller.
	}); err != nil {
		return reverts.Revert{}, false, fmt.Errorf("failed to take the revert %s: %w", id, err)
	}
	if !taken.Running() {
		return taken, true, nil
	}

	kept := taken.TakeSnapshot()
	out, err := u.reverter.Execute(ctx, revert_player_usecase.In{
		Scope: kept.Caller.Scope, Account: kept.Caller.Account, DryRun: kept.DryRun,
	})
	counts := reverts.Counts{Touched: out.Touched, Held: out.Held, Restored: out.Restored, Shields: out.Shields}

	end := func(revert reverts.Revert, at time.Time) (reverts.Revert, error) { return revert.Done(counts, at) }
	switch {
	case err == nil:
	case ctx.Err() != nil, errors.Is(err, revert_player_usecase.ErrArenaPlays), errors.Is(err, revert_player_usecase.ErrMapChanged):
		end = func(revert reverts.Revert, at time.Time) (reverts.Revert, error) { return revert.Interrupted(at) }
	default:
		end = func(revert reverts.Revert, at time.Time) (reverts.Revert, error) { return revert.Failed(counts, at) }
	}

	endCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), endTimeout)
	defer cancel()
	var ended reverts.Revert
	if keepErr := u.store.Change(endCtx, id, func(revert reverts.Revert) (reverts.Revert, error) {
		var err error
		ended, err = end(revert, u.clock.Now())
		return ended, err
	}); keepErr != nil {
		return taken, true, errors.Join(err, fmt.Errorf("failed to keep the end of the revert %s: %w", id, keepErr))
	}
	return ended, true, err
}
