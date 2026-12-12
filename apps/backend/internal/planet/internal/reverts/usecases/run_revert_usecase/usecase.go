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
	StopRunning(ctx context.Context, at time.Time) (reverts.Revert, bool, error)
	ReleaseClaim(ctx context.Context, at time.Time) (reverts.Revert, bool, error)
	Claim(ctx context.Context, at time.Time) (reverts.Revert, bool, error)
	Finish(ctx context.Context, result reverts.Revert) (reverts.Revert, error)
}

type Map interface {
	Stage() clicks.Stage
}

type Reverter interface {
	Execute(ctx context.Context, in revert_player_usecase.In) (revert_player_usecase.Out, error)
	Flush(ctx context.Context) error
}

type Executor interface {
	Execute(ctx context.Context) (reverts.Revert, bool, error)
	// Drain only releases an uncertain claim or persists the worker's existing result.
	Drain(ctx context.Context) (reverts.Revert, bool, error)
}

// One bound for a completion attempt and for the entire shutdown drain.
const endTimeout = 10 * time.Second

func New(store Store, tiles Map, reverter Reverter, clock cptime.Clock) *UseCase {
	return &UseCase{store: store, tiles: tiles, reverter: reverter, clock: clock, recovering: true}
}

// UseCase belongs to the single, serial planet-reverts runner. Resolve any uncertain state before
// taking new work, even during an arena. A job left running at boot may have crashed the process,
// while one whose claim failed cannot have started work. Only the latter is safe to requeue.
type UseCase struct {
	store    Store
	tiles    Map
	reverter Reverter
	clock    cptime.Clock

	recovering  bool
	unconfirmed bool
	pending     *completion
}

type completion struct {
	taken      reverts.Revert
	result     reverts.Revert
	cause      error
	needsFlush bool
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context) (reverts.Revert, bool, error) {
	if ctx.Err() != nil {
		return reverts.Revert{}, false, nil
	}
	if u.pending != nil || u.unconfirmed {
		return u.Drain(ctx)
	}
	if u.recovering {
		stopped, found, err := u.store.StopRunning(ctx, u.clock.Now())
		if found || err != nil {
			return stopped, found, err //nolint:wrapcheck // the store names the transition.
		}
		u.recovering = false
	}
	if u.tiles.Stage().Map != clicks.World || ctx.Err() != nil {
		return reverts.Revert{}, false, nil
	}
	taken, found, err := u.store.Claim(ctx, u.clock.Now())
	if err != nil {
		// The UPDATE can commit even if its answer is lost.
		u.unconfirmed = true
		return reverts.Revert{}, false, fmt.Errorf("failed to claim the next revert: %w", err)
	}
	if !found {
		return reverts.Revert{}, false, nil
	}

	u.pending, err = u.run(ctx, taken)
	if err != nil {
		return taken, true, err
	}
	if ctx.Err() != nil {
		// The runner drains with its own deadline after cancellation.
		return reverts.Revert{}, false, nil
	}
	return u.finish(ctx)
}

func (u *UseCase) run(ctx context.Context, taken reverts.Revert) (*completion, error) {
	kept := taken.TakeSnapshot()
	var out revert_player_usecase.Out
	cause := ctx.Err()
	if cause == nil {
		out, cause = u.reverter.Execute(ctx, revert_player_usecase.In{
			Scope: kept.Caller.Scope, Account: kept.Caller.Account, DryRun: kept.DryRun,
		})
	}
	counts := reverts.Counts{Touched: out.Touched, Held: out.Held, Restored: out.Restored, Shields: out.Shields}
	at := u.clock.Now()
	var result reverts.Revert
	var err error
	switch {
	case cause == nil:
		result, err = taken.Done(counts, at)
	case ctx.Err() != nil, errors.Is(cause, revert_player_usecase.ErrArenaPlays), errors.Is(cause, revert_player_usecase.ErrMapChanged):
		result, err = taken.Interrupted(at)
	default:
		result, err = taken.Failed(counts, at)
	}
	if err != nil {
		return nil, fmt.Errorf("invalid claim for revert %s: %w", kept.ID, err)
	}
	return &completion{taken: taken, result: result, cause: cause, needsFlush: cause == nil && !kept.DryRun}, nil
}

func (u *UseCase) Drain(ctx context.Context) (reverts.Revert, bool, error) {
	if u.pending != nil {
		return u.finish(ctx)
	}
	if u.unconfirmed {
		released, found, err := u.store.ReleaseClaim(ctx, u.clock.Now())
		if err != nil {
			return reverts.Revert{}, false, fmt.Errorf("failed to release an uncertain claim: %w", err)
		}
		u.unconfirmed = false
		return released, found, nil
	}
	return reverts.Revert{}, false, nil
}

func (u *UseCase) finish(ctx context.Context) (reverts.Revert, bool, error) {
	endCtx, cancel := context.WithTimeout(ctx, endTimeout)
	defer cancel()

	pending := u.pending
	if pending.needsFlush {
		if err := u.reverter.Flush(endCtx); err != nil {
			return pending.taken, true, fmt.Errorf("failed to persist revert %s: %w", pending.taken.TakeSnapshot().ID, err)
		}
		pending.needsFlush = false
	}
	ended, err := u.store.Finish(endCtx, pending.result)
	if err != nil {
		// A missing or already resolved row cannot accept the result. A connection error can be retried.
		if errors.Is(err, reverts.ErrNoRevert) || errors.Is(err, reverts.ErrNotRunning) {
			u.pending = nil
		}
		return pending.taken, true, errors.Join(pending.cause, fmt.Errorf("failed to keep the end of the revert %s: %w",
			pending.taken.TakeSnapshot().ID, err))
	}
	u.pending = nil
	return ended, true, pending.cause
}
