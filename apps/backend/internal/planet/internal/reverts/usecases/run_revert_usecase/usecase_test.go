package run_revert_usecase_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/revert_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/run_revert_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type stage struct {
	playing clicks.Stage
}

func (s *stage) Stage() clicks.Stage { return s.playing }

type reverter struct {
	asked        []revert_player_usecase.In
	out          revert_player_usecase.Out
	err          error
	afterExecute func()
	flush        func(context.Context) error
	flushes      int
}

func (r *reverter) Execute(_ context.Context, in revert_player_usecase.In) (revert_player_usecase.Out, error) {
	r.asked = append(r.asked, in)
	if r.afterExecute != nil {
		r.afterExecute()
	}
	return r.out, r.err
}

func (r *reverter) Flush(ctx context.Context) error {
	r.flushes++
	if r.flush != nil {
		return r.flush(ctx)
	}
	return nil
}

var at = time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC)

type fixture struct {
	store    *reverts.MemoryStore
	tiles    *stage
	reverter *reverter
	clock    *cptime.FixedClock
	useCase  *run_revert_usecase.UseCase
}

func setup() fixture {
	f := fixture{
		store: reverts.NewMemoryStore(), tiles: &stage{playing: clicks.WorldStage}, reverter: &reverter{},
		clock: cptime.NewFixedClock(at),
	}
	f.useCase = run_revert_usecase.New(f.store, f.tiles, f.reverter, f.clock)
	return f
}

func (f fixture) ask(t *testing.T, n byte, caller ledger.Caller, dryRun bool, after time.Duration) reverts.ID {
	t.Helper()
	id := reverts.ID{15: n}
	require.NoError(t, f.store.Add(t.Context(),
		reverts.Asked(id, caller, dryRun, reverts.OperatorOf(reverts.AccountID{15: 9}, ""), at.Add(after))))
	return id
}

func TestItRunsTheOldestRevertAndKeepsWhatItGaveBack(t *testing.T) {
	f := setup()
	later := f.ask(t, 1, ledger.Caller{Scope: "1.1.1.1"}, false, time.Minute)
	first := f.ask(t, 2, ledger.Caller{Account: "0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10"}, true, 0)
	f.reverter.out = revert_player_usecase.Out{Touched: 40, Held: 31, Restored: 30, Shields: 12}
	f.clock.Advance(time.Hour)

	revert, ran, err := f.useCase.Execute(t.Context())
	require.NoError(t, err)

	assert.True(t, ran)
	assert.Equal(t, []revert_player_usecase.In{{Account: "0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10", DryRun: true}}, f.reverter.asked)
	kept := f.store.Kept(first)
	assert.Equal(t, kept, revert.TakeSnapshot())
	assert.Equal(t, reverts.Done, kept.State)
	assert.Equal(t, reverts.Counts{Touched: 40, Held: 31, Restored: 30, Shields: 12}, kept.Counts)
	assert.Equal(t, at.Add(time.Hour), kept.ChangedAt)
	assert.Equal(t, reverts.Waiting, f.store.Kept(later).State, "one revert at a time")
	assert.Zero(t, f.reverter.flushes, "a dry run makes no writes to persist")
}

func TestNothingRunsWhileAnArenaPlays(t *testing.T) {
	f := setup()
	id := f.ask(t, 1, ledger.Caller{Scope: "9.9.9.9"}, false, 0)
	f.tiles.playing = clicks.MapID("battle").On(clicks.TestBoard)

	_, ran, err := f.useCase.Execute(t.Context())
	require.NoError(t, err)

	assert.False(t, ran)
	assert.Empty(t, f.reverter.asked)
	assert.Equal(t, reverts.Waiting, f.store.Kept(id).State)
}

func TestNothingRunsWhenNoRevertWaits(t *testing.T) {
	f := setup()

	_, ran, err := f.useCase.Execute(t.Context())
	require.NoError(t, err)

	assert.False(t, ran)
}

func TestAFailedRevertKeepsWhatItGaveBackBeforeTheError(t *testing.T) {
	f := setup()
	id := f.ask(t, 1, ledger.Caller{Scope: "9.9.9.9"}, false, 0)
	cause := errors.New("failed to restore tiles")
	f.reverter.out, f.reverter.err = revert_player_usecase.Out{Touched: 900, Held: 512, Restored: 256}, cause

	_, ran, err := f.useCase.Execute(t.Context())

	require.ErrorIs(t, err, cause)
	assert.True(t, ran)
	assert.Equal(t, reverts.Failed, f.store.Kept(id).State)
	assert.Equal(t, reverts.Counts{Touched: 900, Held: 512, Restored: 256}, f.store.Kept(id).Counts)

	_, ran, err = f.useCase.Execute(t.Context())
	require.NoError(t, err)
	assert.False(t, ran, "a failed revert never runs again on its own")
}

func TestARevertStoppedAsItRanWaitsToRunAgain(t *testing.T) {
	for name, cause := range map[string]error{
		"the server stopped": context.Canceled,
		"an arena opened":    fmt.Errorf("%w: world on board 1, then battle on board 1", revert_player_usecase.ErrMapChanged),
		"an arena plays":     fmt.Errorf("%w: battle", revert_player_usecase.ErrArenaPlays),
	} {
		t.Run(name, func(t *testing.T) {
			f := setup()
			id := f.ask(t, 1, ledger.Caller{Scope: "9.9.9.9"}, false, 0)
			f.reverter.out, f.reverter.err = revert_player_usecase.Out{Touched: 900, Held: 512, Restored: 256}, cause
			ctx, cancel := context.WithCancel(t.Context())
			if errors.Is(cause, context.Canceled) {
				f.reverter.afterExecute = cancel
			}
			defer cancel()

			_, ran, err := f.useCase.Execute(ctx)
			if ctx.Err() != nil {
				require.NoError(t, err)
				_, ran, err = f.useCase.Drain(t.Context())
			}

			require.ErrorIs(t, err, cause)
			assert.True(t, ran)
			kept := f.store.Kept(id)
			assert.Equal(t, reverts.Waiting, kept.State, "kept past the stop")
			assert.Equal(t, reverts.Counts{}, kept.Counts, "it gives back the rest when it runs again")
		})
	}
}

func TestARevertLeftRunningByADeadServerIsStoppedForGood(t *testing.T) {
	f := setup()
	id := f.ask(t, 1, ledger.Caller{Scope: "9.9.9.9"}, false, 0)
	_, found, err := f.store.Claim(t.Context(), at)
	require.NoError(t, err)
	require.True(t, found)
	f.tiles.playing = clicks.MapID("battle").On(clicks.TestBoard)

	revert, ran, err := f.useCase.Execute(t.Context())
	require.NoError(t, err)

	assert.True(t, ran)
	assert.Equal(t, reverts.Stopped, revert.TakeSnapshot().State)
	assert.Equal(t, reverts.Stopped, f.store.Kept(id).State)
	assert.Empty(t, f.reverter.asked, "it may be what killed the server")
}

type failFirstFinish struct {
	*reverts.MemoryStore
	err error
}

func (s *failFirstFinish) Finish(ctx context.Context, result reverts.Revert) (reverts.Revert, error) {
	if s.err != nil {
		err := s.err
		s.err = nil
		return reverts.Revert{}, err
	}
	return s.MemoryStore.Finish(ctx, result) //nolint:wrapcheck // preserve the underlying store error after the simulated failure.
}

func TestAFailedResultWriteRetriesOnlyTheWriteEvenDuringAnArena(t *testing.T) {
	f := setup()
	id := f.ask(t, 1, ledger.Caller{Scope: "9.9.9.9"}, false, 0)
	next := f.ask(t, 2, ledger.Caller{Scope: "1.1.1.1"}, false, time.Minute)
	down := errors.New("connection lost")
	store := &failFirstFinish{MemoryStore: f.store, err: down}
	worker := run_revert_usecase.New(store, f.tiles, f.reverter, f.clock)
	f.reverter.out = revert_player_usecase.Out{Restored: 12}
	_, ran, err := worker.Execute(t.Context())
	require.ErrorIs(t, err, down)
	assert.True(t, ran)
	assert.Equal(t, reverts.Running, f.store.Kept(id).State)

	f.tiles.playing = clicks.MapID("battle").On(clicks.TestBoard)
	f.clock.Advance(time.Hour)
	result, ran, err := worker.Execute(t.Context())

	require.NoError(t, err)
	assert.True(t, ran)
	assert.Len(t, f.reverter.asked, 1, "the write was retried without another replay")
	assert.Equal(t, 1, f.reverter.flushes, "the map and ledger are already durable")
	assert.Equal(t, reverts.Done, result.TakeSnapshot().State)
	assert.Equal(t, at, result.TakeSnapshot().ChangedAt)
	assert.Equal(t, 12, f.store.Kept(id).Counts.Restored)
	assert.Equal(t, reverts.Waiting, f.store.Kept(next).State)
}

type lostClaim struct {
	*reverts.MemoryStore
	err  error
	stop func()
}

func (s *lostClaim) Claim(ctx context.Context, at time.Time) (reverts.Revert, bool, error) {
	claimed, found, err := s.MemoryStore.Claim(ctx, at)
	if s.stop != nil {
		s.stop()
	}
	if s.err != nil {
		lost := s.err
		s.err = nil
		return reverts.Revert{}, false, lost
	}
	return claimed, found, err //nolint:wrapcheck // preserve the underlying store error after the simulated failure.
}

func TestAClaimWhoseAnswerWasLostCanRunOnceTheStoreRecovers(t *testing.T) {
	f := setup()
	id := f.ask(t, 1, ledger.Caller{Scope: "9.9.9.9"}, false, 0)
	down := errors.New("connection lost after commit")
	worker := run_revert_usecase.New(&lostClaim{MemoryStore: f.store, err: down}, f.tiles, f.reverter, f.clock)

	_, _, err := worker.Execute(t.Context())
	require.ErrorIs(t, err, down)
	assert.Equal(t, reverts.Running, f.store.Kept(id).State)
	_, _, err = worker.Execute(t.Context())
	require.NoError(t, err)
	assert.Empty(t, f.reverter.asked)
	assert.Equal(t, reverts.Waiting, f.store.Kept(id).State)
	_, _, err = worker.Execute(t.Context())
	require.NoError(t, err)
	assert.Len(t, f.reverter.asked, 1)
	assert.Equal(t, reverts.Done, f.store.Kept(id).State)
}

func TestDoneWaitsForDurableEffectsAndRetriesTheFlushAlone(t *testing.T) {
	f := setup()
	id := f.ask(t, 1, ledger.Caller{Scope: "9.9.9.9"}, false, 0)
	down := errors.New("ledger flush failed")
	f.reverter.flush = func(context.Context) error { return down }
	f.reverter.out = revert_player_usecase.Out{Restored: 12}
	_, ran, err := f.useCase.Execute(t.Context())
	require.ErrorIs(t, err, down)
	assert.True(t, ran)
	assert.Equal(t, reverts.Running, f.store.Kept(id).State)

	f.tiles.playing = clicks.MapID("battle").On(clicks.TestBoard)
	f.reverter.flush = nil
	_, _, err = f.useCase.Execute(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 2, f.reverter.flushes)
	assert.Len(t, f.reverter.asked, 1)
	assert.Equal(t, reverts.Done, f.store.Kept(id).State)
	assert.Equal(t, 12, f.store.Kept(id).Counts.Restored)
}

func TestShutdownReleasesAnUncertainClaimWithoutStartingAnother(t *testing.T) {
	f := setup()
	id := f.ask(t, 1, ledger.Caller{Scope: "9.9.9.9"}, false, 0)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	store := &lostClaim{MemoryStore: f.store, err: context.Canceled, stop: cancel}
	worker := run_revert_usecase.New(store, f.tiles, f.reverter, f.clock)

	run_revert_usecase.NewRunner(time.Millisecond, worker).Run(ctx)

	assert.Empty(t, f.reverter.asked)
	assert.Equal(t, reverts.Waiting, f.store.Kept(id).State)
}

func TestShutdownDrainsPendingEffectsAndResultOnOneDeadlineWithoutClaimingMore(t *testing.T) {
	f := setup()
	first := f.ask(t, 1, ledger.Caller{Scope: "9.9.9.9"}, false, 0)
	second := f.ask(t, 2, ledger.Caller{Scope: "1.1.1.1"}, false, time.Minute)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f.reverter.afterExecute = cancel
	var firstDeadline time.Time
	f.reverter.flush = func(ctx context.Context) error {
		require.NoError(t, ctx.Err(), "the shutdown flush outlives the canceled runner")
		deadline, ok := ctx.Deadline()
		require.True(t, ok)
		if firstDeadline.IsZero() {
			firstDeadline = deadline
			return errors.New("ledger not ready yet")
		}
		assert.Equal(t, firstDeadline, deadline)
		return nil
	}
	store := &failFirstFinish{MemoryStore: f.store, err: errors.New("connection lost")}
	worker := run_revert_usecase.New(store, f.tiles, f.reverter, f.clock)

	run_revert_usecase.NewRunner(time.Millisecond, worker).Run(ctx)

	assert.Equal(t, 2, f.reverter.flushes)
	assert.Len(t, f.reverter.asked, 1)
	assert.Equal(t, reverts.Done, f.store.Kept(first).State)
	assert.Equal(t, reverts.Waiting, f.store.Kept(second).State)
}
