package apply_move_usecase_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/apply_move_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	at  = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	ada = moves.AccountID{15: 1}
)

type store struct {
	pending []moves.Move
	saved   []moves.Move
	reading func()
}

func (s *store) Pending(_ context.Context, most int) ([]moves.Move, error) {
	s.reading()
	return s.pending[:min(most, len(s.pending))], nil
}

func (s *store) Save(ctx context.Context, move moves.Move) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("the move was not saved: %w", err)
	}
	s.saved = append(s.saved, move)
	s.pending = slices.DeleteFunc(s.pending, func(m moves.Move) bool {
		return m.TakeSnapshot().Account == move.TakeSnapshot().Account
	})
	return nil
}

type world struct {
	on      clicks.Stage
	held    map[moves.AccountID][]clicks.Recolored
	playing map[moves.AccountID]time.Time
	moving  func()
	flushed *[]string
}

func (w *world) During(write func(on clicks.Stage)) { write(w.on) }

func (w *world) MoveHeld(account moves.AccountID, _ string, stale time.Time) ([]clicks.Recolored, error) {
	if began, ok := w.playing[account]; ok && began.Before(stale) {
		return nil, clicks.ErrWorldBusy
	}
	w.moving()
	moved := w.held[account]
	delete(w.held, account)
	return moved, nil
}

func (w *world) Flush(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("the tiles were not written: %w", err)
	}
	*w.flushed = append(*w.flushed, "tiles")
	return nil
}

type book struct {
	events  []ledger.Event
	fail    error
	flushed *[]string
}

func (b *book) Append(_ clicks.Stage, event ledger.Event) { b.events = append(b.events, event) }

func (b *book) Flush(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("the ledger was not written: %w", err)
	}
	if b.fail != nil {
		return b.fail
	}
	*b.flushed = append(*b.flushed, "ledger")
	return nil
}

type fixture struct {
	store   *store
	world   *world
	book    *book
	clock   *cptime.FixedClock
	flushed []string
	apply   *apply_move_usecase.UseCase
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	move, err := moves.Snapshot{
		Account: ada, Season: "s1", Flag: "it", Scope: "203.0.113.7", At: at, Until: at.Add(8 * time.Hour), Progress: moves.Pending,
	}.Restore()
	require.NoError(t, err)
	f := &fixture{store: &store{pending: []moves.Move{move}, reading: func() {}}, clock: cptime.NewFixedClock(at.Add(time.Second))}
	f.world = &world{
		on: clicks.WorldStage, held: map[moves.AccountID][]clicks.Recolored{ada: {{Tile: 1, Previous: "de", Shields: 3}}},
		playing: map[moves.AccountID]time.Time{}, moving: func() {}, flushed: &f.flushed,
	}
	f.book = &book{flushed: &f.flushed}
	f.apply = apply_move_usecase.New(f.store, f.world, f.book, func() bool { return false }, f.clock)
	return f
}

func TestAStopDuringTheRepaintStillWritesTheLedgerFirstThenEndsTheMove(t *testing.T) {
	f := newFixture(t)
	ctx, stop := context.WithCancel(t.Context())
	f.world.moving = stop

	out, err := f.apply.Execute(ctx)

	require.NoError(t, err)
	assert.Equal(t, apply_move_usecase.Applied, out.Outcome)
	assert.Equal(t, []string{"ledger", "tiles"}, f.flushed)
	assert.Equal(t, []ledger.Event{ledger.Moving{
		Scope: "203.0.113.7", Account: ada.String(), Country: "it", At: at.Add(time.Second),
		Moved: []clicks.Recolored{{Tile: 1, Previous: "de", Shields: 3}},
	}}, f.book.events)
	require.Len(t, f.store.saved, 1)
	kept := f.store.saved[0].TakeSnapshot()
	assert.Equal(t, moves.Applied, kept.Progress)
	assert.Empty(t, kept.Scope)
}

func TestARepaintWhoseWriteFailedEndsAppliedOnceItsDayIsOver(t *testing.T) {
	f := newFixture(t)
	repaints := 0
	f.world.moving = func() { repaints++ }
	f.book.fail = errors.New("the ledger is down")
	_, err := f.apply.Execute(t.Context())
	require.ErrorIs(t, err, f.book.fail)
	f.book.fail = nil
	f.clock.Advance(8 * time.Hour)

	out, err := f.apply.Execute(t.Context())

	require.NoError(t, err)
	assert.Equal(t, apply_move_usecase.Applied, out.Outcome)
	assert.Equal(t, 1, out.Tiles)
	assert.Equal(t, 1, repaints)
	assert.Equal(t, []string{"ledger", "tiles"}, f.flushed)
	require.Len(t, f.store.saved, 1)
	assert.Equal(t, moves.Applied, f.store.saved[0].TakeSnapshot().Progress)
}

func TestAMoveWhoseAccountPlaysLetsTheMovesAfterItGoFirst(t *testing.T) {
	f := newFixture(t)
	bob := moves.AccountID{15: 2}
	later, err := moves.Snapshot{
		Account: bob, Season: "s1", Flag: "pl", At: at.Add(time.Second), Until: at.Add(8 * time.Hour), Progress: moves.Pending,
	}.Restore()
	require.NoError(t, err)
	f.store.pending = append(f.store.pending, later)
	f.world.held[bob] = []clicks.Recolored{{Tile: 2, Previous: "fr"}}
	f.world.playing[ada] = at

	out, err := f.apply.Execute(t.Context())

	require.NoError(t, err)
	assert.Equal(t, apply_move_usecase.Applied, out.Outcome)
	assert.Equal(t, bob, out.Move.TakeSnapshot().Account)
	out, err = f.apply.Execute(t.Context())
	require.NoError(t, err)
	assert.Equal(t, apply_move_usecase.Waiting, out.Outcome)
	delete(f.world.playing, ada)
	out, err = f.apply.Execute(t.Context())
	require.NoError(t, err)
	assert.Equal(t, apply_move_usecase.Applied, out.Outcome)
	assert.Equal(t, ada, out.Move.TakeSnapshot().Account)
}

func TestOnlyAPlayBegunBeforeTheRunnerFirstReadTheMoveHoldsItBack(t *testing.T) {
	f := newFixture(t)
	read := f.clock.Now()
	f.world.playing[ada] = read.Add(-time.Nanosecond)

	out, err := f.apply.Execute(t.Context())

	require.NoError(t, err)
	assert.Equal(t, apply_move_usecase.Waiting, out.Outcome, "that play may have read the old flag")
	f.clock.Advance(time.Second)
	f.world.playing[ada] = read
	out, err = f.apply.Execute(t.Context())
	require.NoError(t, err)
	assert.Equal(t, apply_move_usecase.Applied, out.Outcome, "that play reads the new flag")
}

func TestAPlayBegunWhileTheRunnerReadsTheMoveHoldsItBack(t *testing.T) {
	f := newFixture(t)
	f.store.reading = func() {
		f.clock.Advance(time.Millisecond)
		f.world.playing[ada] = f.clock.Now()
		f.clock.Advance(time.Millisecond)
	}

	out, err := f.apply.Execute(t.Context())

	require.NoError(t, err)
	assert.Equal(t, apply_move_usecase.Waiting, out.Outcome, "the play may have read the flag before the read saw the commit")
}

func TestAMoveOverdueBehindABusyOneIsDroppedNotApplied(t *testing.T) {
	f := newFixture(t)
	bob := moves.AccountID{15: 2}
	late, err := moves.Snapshot{
		Account: bob, Season: "s1", Flag: "pl", At: at, Until: at.Add(time.Second), Progress: moves.Pending,
	}.Restore()
	require.NoError(t, err)
	f.store.pending = append(f.store.pending, late)
	f.world.held[bob] = []clicks.Recolored{{Tile: 2, Previous: "fr"}}
	f.world.playing[ada] = at

	out, err := f.apply.Execute(t.Context())

	require.NoError(t, err)
	assert.Equal(t, apply_move_usecase.Dropped, out.Outcome)
	assert.Equal(t, bob, out.Move.TakeSnapshot().Account)
	assert.Contains(t, f.world.held, bob, "its land stays where it was")
}

func TestAMoveNeverRepaintsAnotherMapThanTheWorld(t *testing.T) {
	f := newFixture(t)
	f.world.on = clicks.MapID("arena").On(clicks.TestBoard)

	out, err := f.apply.Execute(t.Context())

	require.NoError(t, err)
	assert.Equal(t, apply_move_usecase.Waiting, out.Outcome)
	assert.Empty(t, f.book.events)
	assert.Empty(t, f.flushed)
	assert.Empty(t, f.store.saved)
	f.world.on = clicks.WorldStage
	out, err = f.apply.Execute(t.Context())
	require.NoError(t, err)
	assert.Equal(t, apply_move_usecase.Applied, out.Outcome)
	assert.Equal(t, 1, out.Tiles)
}
