package release_stakes_usecase_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes/usecases/release_stakes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	pot = stakes.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e51"))
	ana = stakes.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e51"))
	at  = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
)

func world(t *testing.T) (*inmemory_tile_storage.Storage, *inmemory_tile_storage.MemoryPersistence, *stakes.MemoryStore, release_stakes_usecase.UseCase) {
	t.Helper()
	rows := inmemory_tile_storage.NewMemoryPersistence(map[uint32]string{1: "fr", 2: "fr"})
	rows.Hold(1, ana)
	rows.Hold(2, ana)
	tiles := inmemory_tile_storage.New(clicks.OneGround{Ground: clicks.GroundOf(clicks.BordersOf(10))}, clicks.NewPlayed(),
		clicks.NoCapitals(), inmemory_tile_storage.Config{}, rows, cpatomic.FakeTransactioner{},
		&inmemory_tile_storage.RecordedPlacements{}, cptime.SystemClock{}, slog.New(slog.DiscardHandler))
	require.NoError(t, tiles.Load(t.Context(), clicks.WorldStage))
	store := stakes.NewMemoryStore()
	desk := stakes.Desk{Config: stakes.Config{Enabled: true}, Lock: &sync.Mutex{}, Store: store, Clock: cptime.NewFixedClock(at)}
	return tiles, rows, store, release_stakes_usecase.UseCase{Desk: desk, Tiles: tiles}
}

func staked(t *testing.T, tiles *inmemory_tile_storage.Storage, store *stakes.MemoryStore) {
	t.Helper()
	marked, err := tiles.Stake(pot, ana, 1, 2)
	require.NoError(t, err)
	require.NoError(t, tiles.Flush(t.Context()))
	require.NoError(t, store.Save(t.Context(), stakes.Opened(pot, at).Placed(stakes.Bet{Account: ana, Epicentre: 1, Tiles: marked}, at)))
}

func TestAReleaseUnfreezesTheTilesAndKeepsTheStakeReleased(t *testing.T) {
	tiles, rows, store, useCase := world(t)
	staked(t, tiles, store)

	require.NoError(t, useCase.Execute(t.Context(), pot))

	assert.Empty(t, rows.StoredStakes())
	assert.Equal(t, map[uint32]string{1: "fr", 2: "fr"}, rows.Stored(), "a release changes no owner")
	assert.Equal(t, stakes.Released, store.Kept(pot).State)
}

func TestTheSecondReleaseChangesNothing(t *testing.T) {
	tiles, _, store, useCase := world(t)
	staked(t, tiles, store)
	require.NoError(t, useCase.Execute(t.Context(), pot))
	first := store.Kept(pot)

	require.NoError(t, useCase.Execute(t.Context(), pot))

	assert.Equal(t, first, store.Kept(pot))
}

func TestAReleaseOfAStakeNeverOpenedClosesItForAnyBet(t *testing.T) {
	_, _, store, useCase := world(t)

	require.NoError(t, useCase.Execute(t.Context(), pot))

	assert.Equal(t, stakes.Released, store.Kept(pot).State)
}

func TestAReleaseWaitsWhileAnArenaPlays(t *testing.T) {
	tiles, rows, store, useCase := world(t)
	staked(t, tiles, store)
	_, err := tiles.Blank(t.Context(), clicks.MapID("battle").On(clicks.TestBoard), []clicks.StartTile{}, nil,
		func(context.Context, clicks.Stage) (bool, error) { return true, nil })
	require.NoError(t, err)

	err = useCase.Execute(t.Context(), pot)

	require.ErrorIs(t, err, clicks.ErrStakesOffMap)
	assert.Equal(t, stakes.Open, store.Kept(pot).State)
	assert.Len(t, rows.StoredStakes(), 2)
}
