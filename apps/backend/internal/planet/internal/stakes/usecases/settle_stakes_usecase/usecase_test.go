package settle_stakes_usecase_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes/usecases/settle_stakes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	pot = stakes.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e61"))
	ana = stakes.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e61"))
	bob = stakes.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e62"))
	cat = stakes.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e63"))
	at  = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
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
	store   *stakes.MemoryStore
	events  *events
	useCase settle_stakes_usecase.UseCase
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
	store := stakes.NewMemoryStore()
	recorded := &events{}
	desk := stakes.Desk{Config: stakes.Config{Enabled: true}, Lock: &sync.Mutex{}, Store: store, Clock: cptime.NewFixedClock(at)}
	return world{
		tiles: tiles, rows: rows, store: store, events: recorded,
		useCase: settle_stakes_usecase.UseCase{
			Desk: desk, Tiles: tiles, Events: recorded, Tx: cpatomic.FakeTransactioner{}, Flags: openFlags{},
		},
	}
}

func (w world) bet(t *testing.T, account stakes.AccountID, epicentre uint32, count int) {
	t.Helper()
	marked, err := w.tiles.Stake(pot, account, epicentre, count)
	require.NoError(t, err)
	require.NoError(t, w.tiles.Flush(t.Context()))
	stake, found, err := w.store.Stake(t.Context(), pot)
	require.NoError(t, err)
	if !found {
		stake = stakes.Opened(pot, at)
	}
	require.NoError(t, w.store.Save(t.Context(), stake.Placed(stakes.Bet{Account: account, Epicentre: epicentre, Tiles: marked}, at)))
}

var receivers = []stakes.Receiver{{Account: bob, Share: 2, Epicentre: 10}, {Account: cat, Share: 1, Epicentre: 1}}

func TestASettlementGivesTheLosersTilesByShareNearestEachReceiver(t *testing.T) {
	w := newWorld(t)
	w.bet(t, ana, 1, 3)
	w.bet(t, bob, 10, 1)

	moved, err := w.useCase.Execute(t.Context(), settle_stakes_usecase.In{Stake: pot, Winner: "de", Receivers: receivers})

	require.NoError(t, err)
	assert.Equal(t, 3, moved)
	assert.Equal(t, map[uint32]string{1: "de", 2: "de", 3: "de", 4: "fr", 10: "de", 11: "de"}, w.rows.Stored())
	assert.Equal(t, map[uint32]stakes.AccountID{1: cat, 2: bob, 3: bob, 4: ana, 10: bob, 11: cat}, w.rows.StoredHolders())
	assert.Equal(t, 4, w.tiles.Shields(2), "a settled tile keeps its shields")
	assert.Empty(t, w.rows.StoredStakes(), "the winners' own and the moved tiles are free again")
	assert.Equal(t, []ledger.Event{
		ledger.Settling{Stake: pot, Account: bob.String(), Country: "de", At: at, Moved: []clicks.Recolored{
			{Tile: 3, Previous: "fr"}, {Tile: 2, Previous: "fr", Shields: 4},
		}},
		ledger.Settling{Stake: pot, Account: cat.String(), Country: "de", At: at, Moved: []clicks.Recolored{
			{Tile: 1, Previous: "fr"},
		}},
	}, w.events.appended, "one event for each receiver")
	kept := w.store.Kept(pot)
	assert.Equal(t, stakes.Settled, kept.State)
	assert.Equal(t, "de", kept.Winner)
	assert.Equal(t, 3, kept.Moved)
}

func TestTheSecondSettlementAnswersTheFirstAndMovesNothing(t *testing.T) {
	w := newWorld(t)
	w.bet(t, ana, 1, 3)
	first, err := w.useCase.Execute(t.Context(), settle_stakes_usecase.In{Stake: pot, Winner: "de", Receivers: receivers})
	require.NoError(t, err)

	second, err := w.useCase.Execute(t.Context(), settle_stakes_usecase.In{Stake: pot, Winner: "de", Receivers: receivers})

	require.NoError(t, err)
	assert.Equal(t, first, second)
	assert.Len(t, w.events.appended, 2)
}

func TestASettledStakeIsNotSettledForAnotherWinner(t *testing.T) {
	w := newWorld(t)
	w.bet(t, ana, 1, 3)
	_, err := w.useCase.Execute(t.Context(), settle_stakes_usecase.In{Stake: pot, Winner: "de", Receivers: receivers})
	require.NoError(t, err)

	_, err = w.useCase.Execute(t.Context(), settle_stakes_usecase.In{Stake: pot, Winner: "fr", Receivers: receivers})

	require.ErrorIs(t, err, stakes.ErrClosed)
}

func TestASettlementForAFlagNobodyPlaysIsRefused(t *testing.T) {
	w := newWorld(t)
	w.bet(t, ana, 1, 3)

	_, err := w.useCase.Execute(t.Context(), settle_stakes_usecase.In{Stake: pot, Winner: "zz", Receivers: receivers})

	require.ErrorIs(t, err, clicks.ErrUnknownCountry)
	assert.Equal(t, stakes.Open, w.store.Kept(pot).State)
	assert.Len(t, w.rows.StoredStakes(), 3)
}

func TestASettlementWaitsWhileAnArenaPlays(t *testing.T) {
	w := newWorld(t)
	w.bet(t, ana, 1, 3)
	_, err := w.tiles.Blank(t.Context(), clicks.MapID("battle").On(clicks.TestBoard), []clicks.StartTile{}, nil,
		func(context.Context, clicks.Stage) (bool, error) { return true, nil })
	require.NoError(t, err)

	_, err = w.useCase.Execute(t.Context(), settle_stakes_usecase.In{Stake: pot, Winner: "de", Receivers: receivers})

	require.ErrorIs(t, err, clicks.ErrStakesOffMap)
	assert.Equal(t, stakes.Open, w.store.Kept(pot).State)
	assert.Empty(t, w.events.appended)
}

func TestASettlementWhoseCommitFailsMovesNoTileAndKeepsNoEvent(t *testing.T) {
	w := newWorld(t)
	w.bet(t, ana, 1, 3)
	w.useCase.Tx = failingTx{}

	_, err := w.useCase.Execute(t.Context(), settle_stakes_usecase.In{Stake: pot, Winner: "de", Receivers: receivers})

	require.ErrorIs(t, err, errLostCommit)
	for _, tile := range []uint32{1, 2, 3} {
		owner, _ := w.tiles.Owner(tile)
		assert.Equal(t, "fr", owner, "tile %d", tile)
	}
	assert.Empty(t, w.events.appended)
}
