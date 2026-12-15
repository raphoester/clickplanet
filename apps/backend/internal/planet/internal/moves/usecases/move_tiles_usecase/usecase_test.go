package move_tiles_usecase_test

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances/postgres_allegiance_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/catalog/postgres_catalog_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/postgres_tile_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/postgres_move_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/apply_move_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/keep_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/move_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/offer_move_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now    = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	ada    = moves.AccountID{15: 1}
	bob    = moves.AccountID{15: 2}
	window = moves.Window{ExpiresAt: now.Add(3 * time.Hour), Season: "s1", StartedAt: now.Add(-time.Hour), DayEndsAt: now.Add(8 * time.Hour)}
)

const sold = "r-0000000001"

type notices struct{ changed chan moves.AccountID }

func (n notices) Changed(id moves.AccountID) {
	if n.changed != nil {
		n.changed <- id
	}
}

type fixture struct {
	db     *cppg.Postgres
	clock  *cptime.FixedClock
	flags  catalog.Catalog
	move   move_tiles_usecase.UseCase
	apply  *apply_move_usecase.UseCase
	locked bool
	tiles  *inmemory_tile_storage.Storage
	events *inmemory_ledger_storage.Storage
	book   allegiances.Book
	store  *postgres_move_store.Store
}

func newFixture(t testing.TB) *fixture {
	t.Helper()
	f := &fixture{
		db:    cppgtest.StartServer(t).OpenNewSchema(t, "planet", migrations.FS),
		clock: cptime.NewFixedClock(now),
	}
	f.flags = catalog.NewCatalog(postgres_catalog_store.New(f.db), catalog.Unlocked)
	require.NoError(t, postgres_tile_store.New(f.db).Save(t.Context(), clicks.WorldStage, []inmemory_tile_storage.Tile{
		{ID: 1, Owner: "de", Holder: ada, Shields: 3}, {ID: 2, Owner: "fr", Holder: ada}, {ID: 3, Owner: "fr", Holder: bob, Shields: 2},
	}, nil, nil))
	f.boot(t)
	return f
}

func (f *fixture) boot(t testing.TB) {
	t.Helper()
	f.bootOn(t, clicks.GroundOf(clicks.BordersOf(10_002)))
}

func (f *fixture) bootOn(t testing.TB, ground *clicks.Ground) {
	t.Helper()
	f.tiles = inmemory_tile_storage.New(
		clicks.OneGround{Ground: ground}, clicks.NewPlayed(), clicks.NoCapitals(),
		inmemory_tile_storage.Config{}, postgres_tile_store.New(f.db), f.db, &inmemory_tile_storage.RecordedPlacements{}, f.clock, nil,
	)
	require.NoError(t, f.tiles.Load(t.Context(), clicks.WorldStage))
	f.events = inmemory_ledger_storage.New(inmemory_ledger_storage.Config{}, postgres_ledger_store.New(f.db), nil)
	require.NoError(t, f.events.Load(t.Context()))
	f.store = postgres_move_store.New(f.db)
	a := postgres_allegiance_store.New(f.db)
	told := &allegiances.RecordedPledges{}
	f.book = allegiances.NewBook(a, f.flags, func() allegiances.Lock { return false }, f.tiles, f.clock, told)
	f.move = move_tiles_usecase.UseCase{
		Policy: moves.Policy{Store: f.store, Flags: f.flags, Map: f.tiles, Allegiances: a, Clock: f.clock, Locked: func() bool { return false }},
		Tx:     f.db, Allegiances: a, Pledges: told, Teller: notices{},
	}
	f.apply = apply_move_usecase.New(f.store, f.tiles, f.events, func() bool { return f.locked }, f.clock)
}

func (f *fixture) status(t *testing.T, w moves.Window) moves.Status {
	t.Helper()
	s, err := f.move.Policy.Status(t.Context(), ada, w)
	require.NoError(t, err)
	return s
}

func (f *fixture) request(ctx context.Context, flag string) (int, error) {
	return f.move.Execute(ctx, move_tiles_usecase.In{Account: ada, Scope: "127.0.0.1", Flag: flag, Window: window, ExpectedSeason: window.Season})
}

func (f *fixture) applied(t testing.TB) apply_move_usecase.Out {
	t.Helper()
	out, err := f.apply.Execute(t.Context())
	require.NoError(t, err)
	return out
}

func (f *fixture) owner(tile uint32) string {
	owner, _ := f.tiles.Owner(tile)
	return owner
}

func (f *fixture) moved(t *testing.T) []ledger.Event {
	t.Helper()
	var events []ledger.Event
	f.events.Replay(func(_ clicks.Stage, event ledger.Event) { events = append(events, event) })
	return events
}

func (f *fixture) kept(t *testing.T, account moves.AccountID) (string, sql.NullString) {
	t.Helper()
	var (
		progress string
		scope    sql.NullString
	)
	require.NoError(t, f.db.On(t.Context()).QueryRowContext(t.Context(),
		`SELECT progress, scope FROM season_moves WHERE account_id = $1`, account.String()).Scan(&progress, &scope))
	return progress, scope
}

func TestConcurrentDestinationsSpendOnceAndTheRunnerRepaintsAfterTheAnswer(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	var wg sync.WaitGroup
	wins := make(chan string, 8)
	start := make(chan struct{})
	for _, flag := range []string{"it", "br", "es", "gb", "us", "ca", "be", "bg"} {
		wg.Go(func() {
			<-start
			n, err := f.request(ctx, flag)
			if err != nil {
				assert.ErrorIs(t, err, moves.ErrUnavailable)
				return
			}
			assert.Equal(t, 2, n)
			wins <- flag
		})
	}
	close(start)
	wg.Wait()
	close(wins)
	require.Len(t, wins, 1)
	flag := <-wins
	assert.Equal(t, "de", f.owner(1), "the answer comes before the repaint")
	held, err := f.book.FlagOf(ctx, clicks.Payer{Account: ada.String()})
	require.NoError(t, err)
	assert.Equal(t, flag, held)
	progress, scope := f.kept(t, ada)
	assert.Equal(t, "pending", progress)
	assert.Equal(t, sql.NullString{String: "127.0.0.1", Valid: true}, scope)

	f.clock.Advance(time.Second)
	out := f.applied(t)

	assert.Equal(t, apply_move_usecase.Applied, out.Outcome)
	assert.Equal(t, 2, out.Tiles)
	progress, scope = f.kept(t, ada)
	assert.Equal(t, "applied", progress)
	assert.False(t, scope.Valid, "the address goes once the move is applied")
	assert.Equal(t, apply_move_usecase.Idle, f.applied(t).Outcome)
	f.boot(t)
	s := f.status(t, window)
	assert.Equal(t, moves.Used, s.State)
	assert.Equal(t, flag, s.AllHeldFor)
	assert.True(t, now.Add(time.Hour).Equal(s.ChangeableAt), "the wait starts at the decision")
	assert.Equal(t, 3, f.tiles.Shields(1))
	assert.Equal(t, []clicks.TileHold{{Tile: 1, Flag: flag, Holder: ada}, {Tile: 3, Flag: "fr", Holder: bob}}, f.tiles.HoldsOf([]uint32{1, 3}))
	assert.Equal(t, []ledger.Event{ledger.Moving{
		Account: ada.String(), Scope: "127.0.0.1", Country: flag, At: now.Add(time.Second),
		Moved: []clicks.Recolored{{Tile: 1, Previous: "de", Shields: 3}, {Tile: 2, Previous: "fr"}},
	}}, f.moved(t), "the event is dated at the repaint")
	f.events.Replay(func(_ clicks.Stage, event ledger.Event) {
		event.Replay(func(take ledger.Taking) { assert.False(t, take.Credited()) })
	})
	require.ErrorIs(t, f.book.Pledge(ctx, clicks.Payer{Account: ada.String()}, "de"), allegiances.ErrChangedTooSoon)
	f.clock.Advance(time.Hour)
	require.NoError(t, f.book.Pledge(ctx, clicks.Payer{Account: ada.String()}, "de"))
	f.clock.Advance(time.Hour)
	require.NoError(t, f.flags.Open(ctx, sold, now))
	_, err = f.store.Offer(ctx, ada, sold, f.clock.Now())
	require.NoError(t, err)
	_, err = f.request(ctx, sold)
	require.ErrorIs(t, err, moves.ErrUnavailable)
	require.NoError(t, f.flags.Close(ctx, sold, f.clock.Now()))
	assert.Equal(t, moves.Used, f.status(t, window).State)
	next := moves.Window{ExpiresAt: window.ExpiresAt, Season: "s2", StartedAt: f.clock.Now(), DayEndsAt: window.DayEndsAt}
	assert.Equal(t, moves.Available, f.status(t, next).State)
	in := move_tiles_usecase.In{Account: ada, Flag: "fr", Window: next, ExpectedSeason: window.Season}
	_, err = f.move.Execute(ctx, in)
	require.ErrorIs(t, err, moves.ErrUnavailable)
	in.ExpectedSeason = next.Season
	_, err = f.move.Execute(ctx, in)
	require.NoError(t, err)
}

func TestPromptsNeverReleaseTheWaitOrGateTheFreeMove(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	offer := offer_move_usecase.New(f.store, notices{})
	keep := keep_tiles_usecase.New(f.store, f.clock, notices{})
	payer := clicks.Payer{Account: ada.String()}
	require.NoError(t, f.book.Pledge(ctx, payer, "de"))
	require.NoError(t, f.book.Pledge(ctx, payer, "it"))
	for _, flag := range []string{"br", sold, sold} {
		require.NoError(t, offer.Execute(ctx, offer_move_usecase.In{Account: ada, Flag: flag, At: now}))
	}
	s := f.status(t, window)
	assert.Equal(t, moves.Paused, s.State)
	assert.Empty(t, s.Offer)
	_, err := f.request(ctx, "br")
	require.ErrorIs(t, err, moves.ErrUnavailable)
	require.NoError(t, keep.Execute(ctx, keep_tiles_usecase.In{Account: ada, Flag: "br"}))
	require.ErrorIs(t, f.book.Pledge(ctx, payer, "fr"), allegiances.ErrChangedTooSoon)
	require.NoError(t, offer.Execute(ctx, offer_move_usecase.In{Account: ada, Flag: "br", At: now}))
	f.clock.Advance(time.Hour)
	assert.Empty(t, f.status(t, window).Offer)
	require.NoError(t, f.flags.Open(ctx, sold, now))
	assert.Equal(t, sold, f.status(t, window).Offer)
	require.NoError(t, f.flags.Close(ctx, sold, f.clock.Now()))
	assert.Empty(t, f.status(t, window).Offer)
	_, err = f.request(ctx, sold)
	require.ErrorIs(t, err, clicks.ErrUnknownCountry)
	_, err = f.request(ctx, "es")
	require.NoError(t, err)
}

func TestNoChangeAndAFailedSpendNeverSpendOrPledge(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	for _, account := range []moves.AccountID{bob, {15: 3}} {
		_, err := f.move.Execute(ctx, move_tiles_usecase.In{Account: account, Flag: "fr", Window: window, ExpectedSeason: window.Season})
		require.ErrorIs(t, err, moves.ErrUnavailable)
		usage, err := f.store.Usage(ctx, account, window)
		require.NoError(t, err)
		assert.False(t, usage.Used)
	}
	_, err := f.db.On(ctx).ExecContext(ctx, `ALTER TABLE season_moves ADD CONSTRAINT fail_move CHECK (flag <> 'es')`)
	require.NoError(t, err)

	_, err = f.request(ctx, "es")

	require.ErrorContains(t, err, "fail_move")
	assert.Equal(t, moves.Available, f.status(t, window).State)
	held, err := f.book.FlagOf(ctx, clicks.Payer{Account: ada.String()})
	require.NoError(t, err)
	assert.Empty(t, held)
	assert.Equal(t, apply_move_usecase.Idle, f.applied(t).Outcome)
	assert.Equal(t, "de", f.owner(1))
	assert.Empty(t, f.moved(t))
}

func TestAMoveStillPendingAtBootIsAppliedThenOnWhatTheAccountHolds(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	_, err := f.request(ctx, "it")
	require.NoError(t, err)
	f.boot(t)
	require.Equal(t, moves.Used, f.status(t, window).State)
	require.Equal(t, "de", f.owner(1))
	require.NoError(t, postgres_tile_store.New(f.db).Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{{ID: 4, Owner: "de", Holder: ada}}, nil, nil))
	f.boot(t)

	out := f.applied(t)

	require.Equal(t, apply_move_usecase.Applied, out.Outcome)
	require.Equal(t, 3, out.Tiles, "the repaint moves what the account holds then")
	f.boot(t)
	require.Equal(t, "it", f.status(t, window).AllHeldFor)
	require.Equal(t, 3, f.tiles.Shields(1))
	require.NoError(t, postgres_tile_store.New(f.db).Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{{ID: 5, Owner: "de", Holder: ada}}, nil, nil))
	f.boot(t)
	require.Equal(t, apply_move_usecase.Idle, f.applied(t).Outcome)
	require.Equal(t, "de", f.owner(5), "an applied move never runs again")
	events := f.moved(t)
	require.Len(t, events, 1)
	moving, ok := events[0].(ledger.Moving)
	require.True(t, ok)
	require.Len(t, moving.Moved, 3)
}

func TestAFailedFlushLeavesTheMovePendingAndARetryEndsItWithoutMovingTwice(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	_, err := f.request(ctx, "it")
	require.NoError(t, err)
	_, err = f.db.On(ctx).ExecContext(ctx, `ALTER TABLE ledger_events ADD CONSTRAINT fail_move CHECK (kind <> 'move')`)
	require.NoError(t, err)

	_, err = f.apply.Execute(ctx)

	require.ErrorContains(t, err, "fail_move")
	progress, _ := f.kept(t, ada)
	require.Equal(t, "pending", progress)
	_, err = f.db.On(ctx).ExecContext(ctx, `ALTER TABLE ledger_events DROP CONSTRAINT fail_move`)
	require.NoError(t, err)
	out := f.applied(t)
	require.Equal(t, apply_move_usecase.Applied, out.Outcome)
	require.Equal(t, 2, out.Tiles, "the retry ends the first repaint")
	f.boot(t)
	require.Equal(t, "it", f.status(t, window).AllHeldFor)
	require.Len(t, f.moved(t), 1)
	progress, _ = f.kept(t, ada)
	require.Equal(t, "applied", progress)
}

func TestTheRunnerWaitsForALockedMapAndForThePlaysBegunBeforeItReadTheMove(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	finish := f.tiles.BeginPlay(ada.String())
	_, err := f.request(ctx, "it")
	require.NoError(t, err, "the decision does not wait for play")
	f.clock.Advance(time.Second)
	_, err = f.move.Execute(ctx, move_tiles_usecase.In{Account: bob, Scope: "127.0.0.2", Flag: "it", Window: window, ExpectedSeason: window.Season})
	require.NoError(t, err)
	f.locked = true

	require.Equal(t, apply_move_usecase.Waiting, f.applied(t).Outcome)

	f.locked = false
	out := f.applied(t)
	require.Equal(t, apply_move_usecase.Applied, out.Outcome, "a busy account holds back no other move")
	require.Equal(t, bob, out.Move.TakeSnapshot().Account)
	require.Equal(t, "it", f.owner(3))
	require.Equal(t, apply_move_usecase.Waiting, f.applied(t).Outcome, "a play in flight read the old flag")
	require.NoError(t, f.tiles.Claim(ctx, func(tiles clicks.Claimable) error {
		return tiles.Set(ctx, clicks.TileSnapshot{ID: 4, Owner: "de", Holder: ada}.Restore())
	}))
	require.Equal(t, "de", f.owner(1))
	f.clock.Advance(time.Second)
	fresh := f.tiles.BeginPlay(ada.String())
	defer fresh()
	require.Equal(t, apply_move_usecase.Waiting, f.applied(t).Outcome)
	finish()
	out = f.applied(t)
	require.Equal(t, apply_move_usecase.Applied, out.Outcome, "a play begun after the runner read the move reads the new flag")
	require.Equal(t, ada, out.Move.TakeSnapshot().Account)
	require.Equal(t, 3, out.Tiles)
	require.Equal(t, "it", f.owner(4))
}

func TestAMoveNotAppliedBeforeTheMovesCloseIsDroppedAndStaysSpent(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	_, err := f.request(ctx, "it")
	require.NoError(t, err)
	f.locked = true
	require.Equal(t, apply_move_usecase.Waiting, f.applied(t).Outcome)
	f.clock.Advance(window.DayEndsAt.Add(-time.Hour + time.Minute).Sub(now))

	out := f.applied(t)

	require.Equal(t, apply_move_usecase.Dropped, out.Outcome)
	progress, scope := f.kept(t, ada)
	require.Equal(t, "dropped", progress)
	require.False(t, scope.Valid)
	f.locked = false
	require.Equal(t, apply_move_usecase.Idle, f.applied(t).Outcome)
	require.Equal(t, "de", f.owner(1))
	require.Empty(t, f.moved(t))
	usage, err := f.store.Usage(ctx, ada, window)
	require.NoError(t, err)
	require.True(t, usage.Used)
}

func TestUnappliedAndSupersededResetsFailClosed(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	upcoming := window
	upcoming.Season = "s2"
	upcoming.ResetID = "s2"
	assert.Equal(t, moves.Paused, f.status(t, upcoming).State)
	_, err := f.db.On(ctx).ExecContext(ctx, `INSERT INTO map_resets(id,at) VALUES ('s2',$1)`, now)
	require.NoError(t, err)
	assert.Equal(t, moves.Paused, f.status(t, window).State)
	_, err = f.request(ctx, "it")
	require.ErrorIs(t, err, moves.ErrUnavailable)
	assert.Equal(t, moves.Available, f.status(t, upcoming).State)
}

func TestPromptHeardBeforeCatalogOpens(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	heard := make(chan moves.AccountID, 3)
	prompt := offer_move_usecase.New(f.store, notices{changed: heard})
	require.NoError(t, prompt.Execute(ctx, offer_move_usecase.In{Account: ada, Flag: sold, At: now}))
	require.Len(t, heard, 1)
	require.Empty(t, f.status(t, window).Offer)
	require.NoError(t, f.flags.Open(ctx, sold, now))
	require.NoError(t, prompt.Opened(ctx, sold))
	require.Len(t, heard, 2)
	require.Equal(t, ada, <-heard)
	require.Equal(t, ada, <-heard)
	require.Equal(t, sold, f.status(t, window).Offer)
}

type duringPreparation struct {
	cpatomic.Transactioner
	play func()
}

func (tx duringPreparation) InTx(ctx context.Context, do func(context.Context) error) error {
	tx.play()
	return tx.Transactioner.InTx(ctx, do)
}

func TestWindowExpiresAfterPreflight(t *testing.T) {
	f := newFixture(t)
	f.move.Tx = duringPreparation{f.db, func() { f.clock.Advance(3 * time.Hour) }}
	_, err := f.request(t.Context(), "it")
	require.ErrorIs(t, err, moves.ErrUnavailable)
	f.boot(t)
	fresh := window
	fresh.ExpiresAt = f.clock.Now().Add(time.Second)
	require.Equal(t, moves.Available, f.status(t, fresh).State)
	require.Equal(t, "de", f.owner(1))
}

func TestABusyPledgeRefusesTheMoveWithoutWaiting(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	require.NoError(t, postgres_allegiance_store.New(f.db).Change(ctx, allegiances.Account(ada.String()),
		func(a allegiances.Allegiance) (allegiances.Allegiance, error) {
			_, err := f.request(ctx, "it")
			require.ErrorIs(t, err, moves.ErrUnavailable)
			return a, nil
		}))
	require.Equal(t, moves.Available, f.status(t, window).State)
}

func TestMoveRefusesChangedRulesOrAClosingFlagEvenAfterPreflight(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	require.NoError(t, f.flags.Open(ctx, sold, now))
	var frozen bool
	f.move.Policy.Locked = func() bool { return frozen }
	f.move.Tx = duringPreparation{f.db, func() { frozen = true }}
	_, err := f.request(ctx, sold)
	require.ErrorIs(t, err, moves.ErrUnavailable)
	frozen = false
	f.move.Tx = duringPreparation{f.db, func() { require.NoError(t, f.flags.Close(ctx, sold, now.Add(time.Second))) }}
	_, err = f.request(ctx, sold)
	require.ErrorIs(t, err, clicks.ErrUnknownCountry)
	f.boot(t)
	require.Equal(t, moves.Available, f.status(t, window).State)
	require.Equal(t, apply_move_usecase.Idle, f.applied(t).Outcome)
	require.Equal(t, "de", f.owner(1))
}

func TestAMoveThatWaitsPastItsPlanOnAClosingFlagIsRefusedWithNothingSpent(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	require.NoError(t, f.flags.Open(ctx, sold, now))
	w := window
	w.ExpiresAt = now.Add(100 * time.Millisecond)
	require.NoError(t, f.db.InTx(ctx, func(ctx context.Context) error {
		if err := f.flags.Close(ctx, sold, now.Add(time.Second)); err != nil {
			return fmt.Errorf("could not close the flag: %w", err)
		}
		_, err := f.move.Execute(t.Context(), move_tiles_usecase.In{Account: ada, Flag: sold, Window: w, ExpectedSeason: w.Season})
		require.ErrorIs(t, err, moves.ErrUnavailable)
		return nil
	}))
	require.Equal(t, moves.Available, f.status(t, window).State)
	held, err := f.book.FlagOf(ctx, clicks.Payer{Account: ada.String()})
	require.NoError(t, err)
	require.Empty(t, held)
}

func TestScoringCutoffReachedDuringPreparationCancelsTheMove(t *testing.T) {
	f := newFixture(t)
	w := window
	w.DayEndsAt = now.Add(time.Hour + time.Second)
	f.move.Tx = duringPreparation{f.db, func() { f.clock.Advance(time.Second) }}
	_, err := f.move.Execute(t.Context(), move_tiles_usecase.In{Account: ada, Flag: "it", Window: w, ExpectedSeason: w.Season})
	require.ErrorIs(t, err, moves.ErrUnavailable)
	f.boot(t)
	require.Equal(t, moves.Available, f.status(t, window).State)
}

func BenchmarkSeasonMove(b *testing.B) {
	ground, err := embedded_board.Shipped("earth-1")
	require.NoError(b, err)
	for _, size := range []int{10_000, 100_000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			f := newFixture(b)
			for b.Loop() {
				b.StopTimer()
				_, err := f.db.On(b.Context()).ExecContext(b.Context(), `
					TRUNCATE season_moves, allegiances, ledger_events, tiles, provinces;
				`)
				require.NoError(b, err)
				_, err = f.db.On(b.Context()).ExecContext(b.Context(), `
					INSERT INTO tiles (map,board,id,country,shields,holder)
					SELECT 'world', 1, id, 'de', id % 4, $1 FROM generate_series(1, $2::integer) id
				`, ada.String(), size)
				require.NoError(b, err)
				f.bootOn(b, ground)
				b.StartTimer()
				n, err := f.request(b.Context(), "it")
				require.NoError(b, err)
				require.Equal(b, size, n)
				out := f.applied(b)
				require.Equal(b, size, out.Tiles)
			}
		})
	}
}
