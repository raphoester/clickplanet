package transfer_tiles_usecase_test

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/transfer_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	anasLock = locks.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e61"))
	bobsLock = locks.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e62"))
	handed   = locks.TransferID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e63"))
	ana      = locks.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e61"))
	bob      = locks.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e62"))
	cat      = locks.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e63"))
	at       = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	board    = clicks.BoardName("test-board")
)

type openFlags struct{}

func (openFlags) Playable(_ context.Context, flag string) (bool, error) {
	return flag == "fr" || flag == "de", nil
}

type events struct {
	appended []ledger.Event
}

func (e *events) AppendWith(
	ctx context.Context, _ clicks.Stage, tx cpatomic.Transactioner, keep func(context.Context) ([]ledger.Event, error),
) error {
	var kept []ledger.Event
	if err := tx.InTx(ctx, func(ctx context.Context) error {
		var err error
		kept, err = keep(ctx)
		return err
	}); err != nil {
		return err //nolint:wrapcheck // a test's fake.
	}
	e.appended = append(e.appended, kept...)
	return nil
}

type failingTx struct{}

var errLostCommit = errors.New("the commit failed")

func (failingTx) InTx(ctx context.Context, do func(context.Context) error) error {
	if err := do(ctx); err != nil {
		return err
	}
	return errLostCommit
}

type world struct {
	tiles   *inmemory_tile_storage.Storage
	rows    *inmemory_tile_storage.MemoryPersistence
	store   *locks.MemoryStore
	events  *events
	useCase transfer_tiles_usecase.UseCase
}

func newWorld(t *testing.T) world {
	t.Helper()
	pins := make([]clicks.Pin, 12)
	for i := range pins {
		pins[i] = clicks.Pin{Longitude: float64(i+1) * 10}
	}
	ground := clicks.PlacedGround(clicks.BordersOf(12), clicks.NewCapitals(map[string]uint32{}), pins, nil)
	rows := inmemory_tile_storage.NewMemoryPersistence(map[uint32]string{1: "fr", 2: "fr", 3: "fr", 4: "fr", 10: "de", 11: "de"})
	for _, tile := range []uint32{1, 2, 3, 4} {
		rows.Hold(tile, ana)
	}
	rows.Hold(10, bob)
	rows.Hold(11, cat)
	rows.Shield(2, 4)
	tiles := inmemory_tile_storage.New(clicks.OneGround{Ground: ground}, clicks.NewPlayed(), clicks.NoCapitals(),
		inmemory_tile_storage.Config{}, rows, cpatomic.FakeTransactioner{}, &inmemory_tile_storage.RecordedPlacements{},
		cptime.SystemClock{}, slog.New(slog.DiscardHandler))
	require.NoError(t, tiles.Load(t.Context(), clicks.WorldStage))
	store := locks.NewMemoryStore()
	recorded := &events{}
	desk := locks.Desk{Mutex: &sync.Mutex{}, Store: store, Clock: cptime.NewFixedClock(at)}
	return world{
		tiles: tiles, rows: rows, store: store, events: recorded,
		useCase: transfer_tiles_usecase.UseCase{Desk: desk, Tiles: tiles, Events: recorded, Tx: cpatomic.FakeTransactioner{}, Flags: openFlags{}},
	}
}

func (w world) lock(t *testing.T, lock locks.ID, holder locks.AccountID, tiles ...uint32) {
	t.Helper()
	require.NoError(t, w.tiles.Lock(lock, holder, board, tiles))
	require.NoError(t, w.tiles.Flush(t.Context()))
	require.NoError(t, w.store.Save(t.Context(), locks.Taken(lock, holder, at)))
}

var items = []clicks.Handover{
	{Tile: 3, To: bob, Country: "de"}, {Tile: 2, To: bob, Country: "de"}, {Tile: 1, To: cat, Country: "de"},
}

func in(items ...clicks.Handover) transfer_tiles_usecase.In {
	return transfer_tiles_usecase.In{Transfer: handed, Locks: []locks.ID{anasLock, bobsLock}, Board: board, Items: items}
}

func TestATransferMovesTheItemsFreesTheLocksAndTellsEachGift(t *testing.T) {
	w := newWorld(t)
	w.lock(t, anasLock, ana, 1, 2, 3)
	w.lock(t, bobsLock, bob, 10)

	moved, err := w.useCase.Execute(t.Context(), in(items...))

	require.NoError(t, err)
	assert.Equal(t, 3, moved)
	assert.Equal(t, map[uint32]string{1: "de", 2: "de", 3: "de", 4: "fr", 10: "de", 11: "de"}, w.rows.Stored())
	assert.Equal(t, map[uint32]locks.AccountID{1: cat, 2: bob, 3: bob, 4: ana, 10: bob, 11: cat}, w.rows.StoredHolders())
	assert.Equal(t, 4, w.tiles.Shields(2), "a transferred tile keeps its shields")
	assert.Empty(t, w.rows.StoredLocks(), "every tile of the locks is free again")
	assert.Equal(t, []ledger.Event{
		ledger.Transferring{Transfer: handed, From: ana.String(), Account: bob.String(), Country: "de", At: at, Moved: []clicks.Recolored{
			{Tile: 3, Previous: "fr"}, {Tile: 2, Previous: "fr", Shields: 4},
		}},
		ledger.Transferring{Transfer: handed, From: ana.String(), Account: cat.String(), Country: "de", At: at, Moved: []clicks.Recolored{
			{Tile: 1, Previous: "fr"},
		}},
	}, w.events.appended, "one event for each giver and receiver")
	assert.True(t, w.store.Kept(anasLock).Freed)
	assert.True(t, w.store.Kept(bobsLock).Freed)
}

func TestTheSecondTransferAnswersTheFirstAndMovesNothing(t *testing.T) {
	w := newWorld(t)
	w.lock(t, anasLock, ana, 1, 2, 3)
	w.lock(t, bobsLock, bob, 10)
	first, err := w.useCase.Execute(t.Context(), in(items...))
	require.NoError(t, err)

	second, err := w.useCase.Execute(t.Context(), in(items...))

	require.NoError(t, err)
	assert.Equal(t, first, second)
	assert.Len(t, w.events.appended, 2)
}

type closedFlags struct{}

func (closedFlags) Playable(context.Context, string) (bool, error) {
	return false, nil
}

func TestATransferAskedAgainAfterItsFlagClosedAnswersWhatItMoved(t *testing.T) {
	w := newWorld(t)
	w.lock(t, anasLock, ana, 1, 2, 3)
	w.lock(t, bobsLock, bob, 10)
	first, err := w.useCase.Execute(t.Context(), in(items...))
	require.NoError(t, err)
	w.useCase.Flags = closedFlags{}

	second, err := w.useCase.Execute(t.Context(), in(items...))

	require.NoError(t, err, "the tiles moved before the flag closed: the clash ends, not cancelled")
	assert.Equal(t, first, second)
	assert.Len(t, w.events.appended, 2)
}

func TestATransferToAClosedFlagIsRefused(t *testing.T) {
	w := newWorld(t)
	w.lock(t, anasLock, ana, 1, 2, 3)
	w.lock(t, bobsLock, bob, 10)
	w.useCase.Flags = closedFlags{}

	_, err := w.useCase.Execute(t.Context(), in(items...))

	require.ErrorIs(t, err, clicks.ErrUnknownCountry)
	assert.Empty(t, w.events.appended)
}

func TestATransferOfAFreedLockIsRefused(t *testing.T) {
	w := newWorld(t)
	w.lock(t, anasLock, ana, 1)
	require.NoError(t, w.store.Save(t.Context(), locks.FreedUnseen(bobsLock, at)))

	_, err := w.useCase.Execute(t.Context(), in(clicks.Handover{Tile: 1, To: bob, Country: "de"}))

	require.ErrorIs(t, err, locks.ErrFreed)
	assert.Len(t, w.rows.StoredLocks(), 1)
}

func TestATransferOfAnUnknownLockIsRefused(t *testing.T) {
	w := newWorld(t)
	w.lock(t, anasLock, ana, 1)

	_, err := w.useCase.Execute(t.Context(), in(clicks.Handover{Tile: 1, To: bob, Country: "de"}))

	require.ErrorIs(t, err, locks.ErrUnknown)
}

func TestATransferToAFlagNobodyPlaysIsRefused(t *testing.T) {
	w := newWorld(t)
	w.lock(t, anasLock, ana, 1, 2, 3)
	w.lock(t, bobsLock, bob, 10)

	_, err := w.useCase.Execute(t.Context(), in(clicks.Handover{Tile: 1, To: bob, Country: "zz"}))

	require.ErrorIs(t, err, clicks.ErrUnknownCountry)
	assert.False(t, w.store.Kept(anasLock).Freed)
	assert.Len(t, w.rows.StoredLocks(), 4)
}

func TestATransferWaitsWhileAnArenaPlays(t *testing.T) {
	w := newWorld(t)
	w.lock(t, anasLock, ana, 1, 2, 3)
	w.lock(t, bobsLock, bob, 10)
	_, err := w.tiles.Blank(t.Context(), clicks.MapID("arena").On(clicks.TestBoard), []clicks.StartTile{}, nil,
		func(context.Context, clicks.Stage) (bool, error) { return true, nil })
	require.NoError(t, err)

	_, err = w.useCase.Execute(t.Context(), in(items...))

	require.ErrorIs(t, err, clicks.ErrLocksOffMap)
	assert.False(t, w.store.Kept(anasLock).Freed)
	assert.Empty(t, w.events.appended)
}

func TestATransferWhoseCommitFailsMovesNoTileAndKeepsNoEvent(t *testing.T) {
	w := newWorld(t)
	w.lock(t, anasLock, ana, 1, 2, 3)
	w.lock(t, bobsLock, bob, 10)
	w.useCase.Tx = failingTx{}

	_, err := w.useCase.Execute(t.Context(), in(items...))

	require.ErrorIs(t, err, errLostCommit)
	for _, tile := range []uint32{1, 2, 3} {
		owner, _ := w.tiles.Owner(tile)
		assert.Equal(t, "fr", owner, "tile %d", tile)
	}
	assert.Empty(t, w.events.appended)
}

type slowTiles struct {
	transfer_tiles_usecase.Tiles
	entered, proceed chan struct{}
}

func (s slowTiles) Transfer(
	ctx context.Context, transfer clicks.TransferID, held []clicks.LockID, board clicks.BoardName, items []clicks.Handover,
	commit clicks.CommitTransfer,
) ([]clicks.Given, error) {
	close(s.entered)
	<-s.proceed
	return s.Tiles.Transfer(ctx, transfer, held, board, items, commit) //nolint:wrapcheck // a test's fake.
}

type answer struct {
	moved int
	err   error
}

func TestARetryWhileTheFirstTransferCommitsAnswersWhatItMovedEvenIfTheFlagClosed(t *testing.T) {
	w := newWorld(t)
	w.lock(t, anasLock, ana, 1, 2, 3)
	w.lock(t, bobsLock, bob, 10)
	slow := slowTiles{Tiles: w.tiles, entered: make(chan struct{}), proceed: make(chan struct{})}
	first, retry := w.useCase, w.useCase
	first.Tiles, retry.Flags = slow, closedFlags{}
	firstAnswer, retryAnswer := make(chan answer, 1), make(chan answer, 1)
	go func() {
		moved, err := first.Execute(t.Context(), in(items...))
		firstAnswer <- answer{moved, err}
	}()
	<-slow.entered

	go func() {
		moved, err := retry.Execute(t.Context(), in(items...))
		retryAnswer <- answer{moved, err}
	}()
	select {
	case early := <-retryAnswer:
		require.Failf(t, "the retry answered while the first transfer was committing", "%+v", early)
	case <-time.After(100 * time.Millisecond):
	}
	close(slow.proceed)

	require.Equal(t, answer{moved: 3}, <-firstAnswer)
	assert.Equal(t, answer{moved: 3}, <-retryAnswer, "the tiles moved: the clash ends, not cancelled")
	assert.Len(t, w.events.appended, 2)
}
