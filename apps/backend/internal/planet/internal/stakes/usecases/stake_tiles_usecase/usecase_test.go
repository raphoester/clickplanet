package stake_tiles_usecase_test

import (
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes/usecases/stake_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	pot = stakes.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e41"))
	ana = stakes.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e41"))
	bob = stakes.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e42"))
)

type world struct {
	tiles   *inmemory_tile_storage.Storage
	rows    *inmemory_tile_storage.MemoryPersistence
	store   *stakes.MemoryStore
	useCase stake_tiles_usecase.UseCase
}

func newWorld(t *testing.T, enabled bool) world {
	t.Helper()
	pins := make([]clicks.Pin, 10)
	for i := range pins {
		pins[i] = clicks.Pin{Longitude: float64(i+1) * 10}
	}
	ground := clicks.PlacedGround(clicks.BordersOf(10), clicks.NewCapitals(map[string]uint32{}), pins, nil)
	rows := inmemory_tile_storage.NewMemoryPersistence(map[uint32]string{1: "fr", 2: "fr", 3: "fr", 4: "fr"})
	for _, tile := range []uint32{1, 2, 3, 4} {
		rows.Hold(tile, ana)
	}
	tiles := inmemory_tile_storage.New(clicks.OneGround{Ground: ground}, clicks.NewPlayed(), clicks.NoCapitals(),
		inmemory_tile_storage.Config{}, rows, cpatomic.FakeTransactioner{}, &inmemory_tile_storage.RecordedPlacements{},
		cptime.SystemClock{}, slog.New(slog.DiscardHandler))
	require.NoError(t, tiles.Load(t.Context(), clicks.WorldStage))
	store := stakes.NewMemoryStore()
	desk := stakes.Desk{
		Config: stakes.Config{Enabled: enabled}, Lock: &sync.Mutex{}, Store: store,
		Clock: cptime.NewFixedClock(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)),
	}
	return world{tiles: tiles, rows: rows, store: store, useCase: stake_tiles_usecase.UseCase{Desk: desk, Tiles: tiles}}
}

func TestABetStakesTheNearestTilesAndKeepsThemAtOnce(t *testing.T) {
	w := newWorld(t, true)

	out, err := w.useCase.Execute(t.Context(), stake_tiles_usecase.In{Stake: pot, Account: ana, Epicentre: 1, Count: 2})

	require.NoError(t, err)
	assert.Equal(t, clicks.TestBoard, out.Board)
	assert.Equal(t, []uint32{1, 2}, out.Tiles)
	assert.Equal(t, map[uint32]clicks.StakeID{1: pot, 2: pot}, w.rows.StoredStakes(), "flushed before the stake is kept")
	kept := w.store.Kept(pot)
	assert.Equal(t, stakes.Open, kept.State)
	assert.Equal(t, []stakes.Bet{{Account: ana, Epicentre: 1, Tiles: []uint32{1, 2}}}, kept.Bets)
}

func TestTheSecondCallOfABetAnswersTheTilesItStaked(t *testing.T) {
	w := newWorld(t, true)
	first, err := w.useCase.Execute(t.Context(), stake_tiles_usecase.In{Stake: pot, Account: ana, Epicentre: 3, Count: 2})
	require.NoError(t, err)

	second, err := w.useCase.Execute(t.Context(), stake_tiles_usecase.In{Stake: pot, Account: ana, Epicentre: 1, Count: 4})

	require.NoError(t, err)
	assert.Equal(t, first, second)
	assert.Len(t, w.rows.StoredStakes(), 2)
}

func TestABetAboveTheHoldingsIsRefusedAndKeepsNothing(t *testing.T) {
	w := newWorld(t, true)

	_, err := w.useCase.Execute(t.Context(), stake_tiles_usecase.In{Stake: pot, Account: ana, Epicentre: 3, Count: 5})

	require.ErrorIs(t, err, clicks.ErrTooFewTiles)
	assert.Empty(t, w.rows.StoredStakes())
	_, found, err := w.store.Stake(t.Context(), pot)
	require.NoError(t, err)
	assert.False(t, found)
}

func TestManyAccountsBetIntoOneStake(t *testing.T) {
	w := newWorld(t, true)
	_, err := w.useCase.Execute(t.Context(), stake_tiles_usecase.In{Stake: pot, Account: ana, Epicentre: 3, Count: 1})
	require.NoError(t, err)

	out, err := w.useCase.Execute(t.Context(), stake_tiles_usecase.In{Stake: pot, Account: bob, Epicentre: 3, Count: 0})

	require.NoError(t, err)
	assert.Empty(t, out.Tiles)
	assert.Len(t, w.store.Kept(pot).Bets, 2)
}

func TestNoBetIsTakenWhileAnArenaPlays(t *testing.T) {
	w := newWorld(t, true)
	_, err := w.tiles.Blank(t.Context(), clicks.MapID("battle").On(clicks.TestBoard), []clicks.StartTile{}, nil,
		func(context.Context, clicks.Stage) (bool, error) { return true, nil })
	require.NoError(t, err)

	_, err = w.useCase.Execute(t.Context(), stake_tiles_usecase.In{Stake: pot, Account: ana, Epicentre: 3, Count: 1})

	require.ErrorIs(t, err, clicks.ErrStakesOffMap)
}

func TestNoBetIsTakenWhileTheSwitchIsOff(t *testing.T) {
	w := newWorld(t, false)

	_, err := w.useCase.Execute(t.Context(), stake_tiles_usecase.In{Stake: pot, Account: ana, Epicentre: 3, Count: 1})

	require.ErrorIs(t, err, stakes.ErrOff)
	assert.Empty(t, w.rows.StoredStakes())
}
