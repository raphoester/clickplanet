package move_tiles_usecase_test

import (
	"context"
	"errors"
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
		Tiles:  f.tiles, Events: f.events, Tx: f.store, Allegiances: a, Pledges: told, Teller: notices{},
	}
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

func TestConcurrentDestinationsSpendOnceAndSurviveRestart(t *testing.T) {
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
	f.boot(t)
	s := f.status(t, window)
	assert.Equal(t, moves.Used, s.State)
	assert.Equal(t, flag, s.AllHeldFor)
	assert.True(t, now.Add(time.Hour).Equal(s.ChangeableAt))
	assert.Equal(t, 3, f.tiles.Shields(1))
	assert.Equal(t, []clicks.TileHold{{Tile: 1, Flag: flag, Holder: ada}, {Tile: 3, Flag: "fr", Holder: bob}}, f.tiles.HoldsOf([]uint32{1, 3}))
	assert.Equal(t, ledger.Position(1), f.events.Replay(func(_ clicks.Stage, event ledger.Event) {
		require.IsType(t, ledger.Moving{}, event)
		event.Replay(func(take ledger.Taking) { assert.False(t, take.Credited()) })
	}))
	require.ErrorIs(t, f.book.Pledge(ctx, clicks.Payer{Account: ada.String()}, "de"), allegiances.ErrChangedTooSoon)
	f.clock.Advance(time.Hour)
	require.NoError(t, f.book.Pledge(ctx, clicks.Payer{Account: ada.String()}, "de"))
	f.clock.Advance(time.Hour)
	require.NoError(t, f.flags.Open(ctx, sold, now))
	_, err := f.store.Offer(ctx, ada, sold, f.clock.Now())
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

func TestNoChangeAndFailedCommitNeverSpendOrPledge(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	for _, account := range []moves.AccountID{bob, {15: 3}} {
		_, err := f.move.Execute(ctx, move_tiles_usecase.In{Account: account, Flag: "fr", Window: window, ExpectedSeason: window.Season})
		require.ErrorIs(t, err, moves.ErrUnavailable)
		usage, err := f.store.Usage(ctx, account, window)
		require.NoError(t, err)
		assert.False(t, usage.Used)
	}
	_, err := f.db.On(ctx).ExecContext(ctx, `ALTER TABLE ledger_events ADD CONSTRAINT fail_move CHECK (kind <> 'move')`)
	require.NoError(t, err)
	_, err = f.request(ctx, "es")
	require.Error(t, err)
	assert.Equal(t, moves.Available, f.status(t, window).State)
	owner, _ := f.tiles.Owner(1)
	assert.Equal(t, "de", owner)
	f.boot(t)
	assert.Equal(t, moves.Available, f.status(t, window).State)
	held, err := f.book.FlagOf(ctx, clicks.Payer{Account: ada.String()})
	require.NoError(t, err)
	assert.Empty(t, held)
	assert.Zero(t, f.events.Replay(func(clicks.Stage, ledger.Event) {}))
	owner, _ = f.tiles.Owner(1)
	assert.Equal(t, "de", owner)
}

// Simulate process loss immediately after PostgreSQL commits, before either in-memory publication.
type stopAfterCommit struct{ cpatomic.Transactioner }

func (tx stopAfterCommit) InTx(ctx context.Context, do func(context.Context) error) error {
	if err := tx.Transactioner.InTx(ctx, do); err != nil {
		return err
	}
	panic("process stopped")
}

func TestRestartBeforePublicationRecoversExactlyTheOriginalTiles(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.move.Tx = stopAfterCommit{f.db}
	require.PanicsWithValue(t, "process stopped", func() { _, _ = f.request(ctx, "it") })
	f.boot(t)
	require.Equal(t, moves.Used, f.status(t, window).State)
	require.Equal(t, "it", f.status(t, window).AllHeldFor)
	require.Equal(t, 3, f.tiles.Shields(1))
	require.NoError(t, postgres_tile_store.New(f.db).Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{{ID: 4, Owner: "de", Holder: ada}}, nil, nil))
	f.boot(t)
	f.clock.Advance(time.Hour)
	_, err := f.request(ctx, "it")
	require.ErrorIs(t, err, moves.ErrUnavailable)
	owner, _ := f.tiles.Owner(4)
	require.Equal(t, "de", owner)
	require.Equal(t, ledger.Position(1), f.events.Replay(func(_ clicks.Stage, event ledger.Event) {
		moving, ok := event.(ledger.Moving)
		require.True(t, ok)
		require.Len(t, moving.Moved, 2)
	}))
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

func TestMoveStatementTimeoutIsUnavailable(t *testing.T) {
	f := newFixture(t)
	err := f.store.InTx(t.Context(), func(ctx context.Context) error {
		tx := f.db.On(ctx)
		var timeout string
		require.NoError(t, tx.QueryRowContext(ctx, "SHOW statement_timeout").Scan(&timeout))
		require.Equal(t, "500ms", timeout)
		_, err := tx.ExecContext(ctx, "SET LOCAL statement_timeout = '10ms'")
		require.NoError(t, err)
		if _, err := tx.ExecContext(ctx, "SELECT pg_sleep(1)"); err != nil {
			return fmt.Errorf("waiting for statement timeout: %w", err)
		}
		return nil
	})
	require.ErrorIs(t, err, moves.ErrUnavailable)
}

// The first 10,000-row upsert can exceed 500 ms on a busy runner. Let the
// second batch reach its constraint while keeping the move and lock deadlines.
type batchTestTx struct {
	cpatomic.Transactioner
	db cppg.Conn
}

func (tx batchTestTx) InTx(ctx context.Context, do func(context.Context) error) error {
	return tx.Transactioner.InTx(ctx, func(ctx context.Context) error {
		if _, err := tx.db.On(ctx).ExecContext(ctx, "SET LOCAL statement_timeout = 0"); err != nil {
			return fmt.Errorf("could not disable statement timeout for the batch test: %w", err)
		}
		return do(ctx)
	})
}

func TestFailureInSecondTileBatchLeavesNoFirstBatchAfterRestart(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	tiles := make([]inmemory_tile_storage.Tile, 9_999)
	for i := range tiles {
		tiles[i] = inmemory_tile_storage.Tile{ID: uint32(i + 4), Owner: "de", Holder: ada}
	}
	require.NoError(t, postgres_tile_store.New(f.db).Save(ctx, clicks.WorldStage, tiles, nil, nil))
	f.boot(t)
	_, err := f.db.On(ctx).ExecContext(ctx, `ALTER TABLE tiles ADD CONSTRAINT refuse_last CHECK (id <> 10002 OR country <> 'es')`)
	require.NoError(t, err)
	f.move.Tx = batchTestTx{f.store, f.db}
	_, err = f.request(ctx, "es")
	require.ErrorContains(t, err, "refuse_last")
	f.boot(t)
	require.Equal(t, moves.Available, f.status(t, window).State)
	var repainted int
	require.NoError(t, f.db.On(ctx).QueryRowContext(ctx,
		`SELECT count(*) FROM tiles WHERE holder = $1 AND country = 'es'`, ada.String()).Scan(&repainted))
	require.Zero(t, repainted)
	owner, _ := f.tiles.Owner(1)
	require.Equal(t, "de", owner)
	f.move.Tx = batchTestTx{f.store, f.db}
	n, err := f.request(ctx, "it")
	require.NoError(t, err)
	require.Equal(t, 10_001, n)
	f.boot(t)
	require.Equal(t, "it", f.status(t, window).AllHeldFor)
	require.Equal(t, moves.Used, f.status(t, window).State)
}

// A second request lands after selecting the batch and before validating it.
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
	f.move.Tx = duringPreparation{f.store, func() { f.clock.Advance(3 * time.Hour) }}
	_, err := f.request(t.Context(), "it")
	require.ErrorIs(t, err, moves.ErrUnavailable)
	f.boot(t)
	fresh := window
	fresh.ExpiresAt = f.clock.Now().Add(time.Second)
	require.Equal(t, moves.Available, f.status(t, fresh).State)
	owner, _ := f.tiles.Owner(1)
	require.Equal(t, "de", owner)
}

// The driver lost its answer after sending COMMIT. The server may have applied
// the transaction or discarded it. In both cases the caller sees the same error.
type lostReply struct {
	cppg.Conn
	rollback func()
	lost     bool
}

var errLostReply = errors.New("connection lost during commit")

func (db *lostReply) InTx(ctx context.Context, do func(context.Context) error) error {
	if db.lost {
		return db.Conn.InTx(ctx, do)
	}
	db.lost = true
	err := db.Conn.InTx(ctx, func(ctx context.Context) error {
		if err := do(ctx); err != nil {
			return err
		}
		if db.rollback != nil {
			return errLostReply
		}
		return nil
	})
	if errors.Is(err, errLostReply) {
		db.rollback()
	}
	if err != nil {
		return err
	}
	return errLostReply
}

func TestLostCommitReplySurvivesAnotherWriteFlushAndRestart(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	before := ledger.Taking{Tile: 1, Country: "de", Account: ada.String(), Scope: "127.0.0.1", At: now.Add(-time.Second)}
	after := ledger.Taking{Tile: 3, Country: "fr", Account: bob.String(), Scope: "127.0.0.2", At: now.Add(time.Second)}
	f.events.Append(clicks.WorldStage, before)
	f.move.Tx = postgres_move_store.New(&lostReply{Conn: f.db})
	n, err := f.request(ctx, "it")
	require.NoError(t, err)
	require.Equal(t, 2, n)
	require.Equal(t, "it", f.status(t, window).AllHeldFor)
	_, err = f.tiles.Shield(ctx, 1, "it", 10, clicks.PlacementID{15: 1})
	require.NoError(t, err)
	f.events.Append(clicks.WorldStage, after)
	require.NoError(t, f.tiles.Flush(ctx))
	require.NoError(t, f.events.Flush(ctx))
	f.boot(t)
	status := f.status(t, window)
	require.Equal(t, moves.Used, status.State)
	require.Equal(t, "it", status.AllHeldFor)
	require.Equal(t, now.Add(time.Hour), status.ChangeableAt)
	require.Equal(t, 4, f.tiles.Shields(1))
	var events []ledger.Event
	end := f.events.Replay(func(_ clicks.Stage, event ledger.Event) { events = append(events, event) })
	require.Equal(t, ledger.Position(3), end)
	require.Equal(t, []ledger.Event{before, ledger.Moving{
		Account: ada.String(), Scope: "127.0.0.1", Country: "it", At: now,
		Moved: []clicks.Recolored{{Tile: 1, Previous: "de", Shields: 3}, {Tile: 2, Previous: "fr"}},
	}, after}, events)
}

func TestLostReplyForAnAbortedTransactionNeverPublishesIt(t *testing.T) {
	f := newFixture(t)
	// Another writer wins the same account, season, timestamp and destination.
	// Finding that row cannot turn the aborted transaction into a success.
	f.move.Tx = postgres_move_store.New(&lostReply{Conn: f.db, rollback: func() {
		require.NoError(t, f.store.Spend(t.Context(), ada, window, "it", now))
	}})
	_, err := f.request(t.Context(), "it")
	require.ErrorIs(t, err, errLostReply)
	require.Equal(t, moves.Used, f.status(t, window).State)
	require.Zero(t, f.events.Replay(func(clicks.Stage, ledger.Event) {}))
	owner, _ := f.tiles.Owner(1)
	require.Equal(t, "de", owner)
}

func BenchmarkSeasonMove(b *testing.B) {
	ground, err := embedded_board.Shipped("earth-1")
	require.NoError(b, err)
	for _, size := range []int{10_000, 100_000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			f := newFixture(b)
			var locked float64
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
				f.tiles.ObserveRecolorLock = func(seconds float64) { locked += seconds }
				b.StartTimer()
				n, err := f.request(b.Context(), "it")
				require.NoError(b, err)
				require.Equal(b, size, n)
			}
			b.ReportMetric(locked*1000/float64(b.N), "ms/world-lock")
		})
	}
}

func TestChangedHoldingsCancelTheWholeBatchButUnrelatedPlayCanProceed(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	var finish func()
	f.move.Tx = duringPreparation{f.store, func() { finish = f.tiles.BeginPlay(ada.String()) }}
	_, err := f.request(ctx, "it")
	require.ErrorIs(t, err, moves.ErrUnavailable, "the player's click can still be carrying the old flag")
	finish()
	f.move.Tx = duringPreparation{f.store, func() {
		_, err := f.tiles.Shield(ctx, 1, "de", 10, clicks.PlacementID{15: 1})
		require.NoError(t, err)
	}}
	_, err = f.request(ctx, "it")
	require.ErrorIs(t, err, moves.ErrUnavailable)
	require.Equal(t, moves.Available, f.status(t, window).State)
	require.Equal(t, 4, f.tiles.Shields(1))
	f.move.Tx = duringPreparation{f.store, func() {
		f.clock.Advance(time.Second)
		require.NoError(t, f.tiles.Set(ctx, 4, "br"))
		f.events.Append(clicks.WorldStage, ledger.Taking{Tile: 4, Country: "br", Scope: "127.0.0.1", At: now})
	}}
	n, err := f.request(ctx, "it")
	require.NoError(t, err)
	require.Equal(t, 2, n)
	f.boot(t)
	status := f.status(t, window)
	require.Equal(t, "it", status.AllHeldFor)
	require.Equal(t, f.clock.Now().Add(time.Hour), status.ChangeableAt)
	require.Equal(t, 4, f.tiles.Shields(1))
	owner, _ := f.tiles.Owner(4)
	require.Equal(t, "br", owner)
	var events []ledger.Event
	f.events.Replay(func(_ clicks.Stage, event ledger.Event) { events = append(events, event) })
	require.Len(t, events, 2)
	require.IsType(t, ledger.Taking{}, events[0])
	move, ok := events[1].(ledger.Moving)
	require.True(t, ok)
	require.Equal(t, f.clock.Now(), move.At)
}

func TestBusyStageMapAndPledgeRefuseWithoutWaitingOrLosingDirtyTiles(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	reject := func() {
		_, err := f.request(ctx, "it")
		require.ErrorIs(t, err, moves.ErrUnavailable)
	}
	f.tiles.During(func(clicks.Stage) { reject() })
	require.NoError(t, f.tiles.Claim(ctx, func(clicks.Claimable) error {
		reject()
		return nil
	}))
	_, err := f.tiles.Shield(ctx, 1, "de", 10, clicks.PlacementID{15: 1})
	require.NoError(t, err)
	require.NoError(t, postgres_allegiance_store.New(f.db).Change(ctx, allegiances.Account(ada.String()),
		func(a allegiances.Allegiance) (allegiances.Allegiance, error) {
			reject()
			return a, nil
		}))
	require.NoError(t, f.tiles.Flush(ctx))
	f.boot(t)
	require.Equal(t, 4, f.tiles.Shields(1))
	require.Equal(t, moves.Available, f.status(t, window).State)
	require.Zero(t, f.events.Replay(func(clicks.Stage, ledger.Event) {}))
}

func TestMoveRefusesChangedRulesOrAClosingFlagEvenAfterPreflight(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	require.NoError(t, f.flags.Open(ctx, sold, now))
	var frozen bool
	f.move.Policy.Locked = func() bool { return frozen }
	f.move.Tx = duringPreparation{f.store, func() { frozen = true }}
	_, err := f.request(ctx, sold)
	require.ErrorIs(t, err, moves.ErrUnavailable)
	frozen = false
	f.move.Tx = f.store
	// Preflight still sees the open flag. The decision must respect the same
	// lock as the uncommitted close and give up within the database lock budget.
	require.NoError(t, f.db.InTx(ctx, func(ctx context.Context) error {
		if err := f.flags.Close(ctx, sold, now.Add(time.Second)); err != nil {
			return err
		}
		_, err := f.request(t.Context(), sold)
		require.ErrorIs(t, err, moves.ErrUnavailable)
		return nil
	}))
	f.boot(t)
	require.Equal(t, moves.Available, f.status(t, window).State)
	require.Zero(t, f.events.Replay(func(clicks.Stage, ledger.Event) {}))
	owner, _ := f.tiles.Owner(1)
	require.Equal(t, "de", owner)
}

func TestScoringCutoffReachedDuringPreparationCancelsTheMove(t *testing.T) {
	f := newFixture(t)
	w := window
	w.DayEndsAt = now.Add(time.Hour + time.Second)
	f.move.Tx = duringPreparation{f.store, func() { f.clock.Advance(time.Second) }}
	_, err := f.move.Execute(t.Context(), move_tiles_usecase.In{Account: ada, Flag: "it", Window: w, ExpectedSeason: w.Season})
	require.ErrorIs(t, err, moves.ErrUnavailable)
	f.boot(t)
	require.Equal(t, moves.Available, f.status(t, window).State)
}
