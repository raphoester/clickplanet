package unlock_tiles_usecase_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/unlock_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	held = locks.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e51"))
	ana  = locks.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e51"))
	at   = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
)

func world(t *testing.T) (*inmemory_tile_storage.Storage, *inmemory_tile_storage.MemoryPersistence, *locks.MemoryStore, unlock_tiles_usecase.UseCase) {
	t.Helper()
	rows := inmemory_tile_storage.NewMemoryPersistence(map[uint32]string{1: "fr", 2: "fr"})
	rows.Hold(1, ana)
	rows.Hold(2, ana)
	tiles := inmemory_tile_storage.New(clicks.OneGround{Ground: clicks.GroundOf(clicks.BordersOf(10))}, clicks.NewPlayed(),
		clicks.NoCapitals(), inmemory_tile_storage.Config{}, rows, cpatomic.FakeTransactioner{},
		&inmemory_tile_storage.RecordedPlacements{}, cptime.SystemClock{}, slog.New(slog.DiscardHandler))
	require.NoError(t, tiles.Load(t.Context(), clicks.WorldStage))
	store := locks.NewMemoryStore()
	desk := locks.Desk{Mutex: &sync.Mutex{}, Store: store, Clock: cptime.NewFixedClock(at)}
	return tiles, rows, store, unlock_tiles_usecase.UseCase{Desk: desk, Tiles: tiles}
}

func locked(t *testing.T, tiles *inmemory_tile_storage.Storage, store *locks.MemoryStore) {
	t.Helper()
	require.NoError(t, tiles.Lock(held, ana, "test-board", []uint32{1, 2}))
	require.NoError(t, tiles.Flush(t.Context()))
	require.NoError(t, store.Save(t.Context(), locks.Taken(held, ana, at)))
}

func TestAnUnlockFreesTheTilesAndKeepsTheLockFreed(t *testing.T) {
	tiles, rows, store, useCase := world(t)
	locked(t, tiles, store)

	require.NoError(t, useCase.Execute(t.Context(), held))

	assert.Empty(t, rows.StoredLocks())
	assert.Equal(t, map[uint32]string{1: "fr", 2: "fr"}, rows.Stored(), "an unlock changes no owner")
	assert.Equal(t, locks.Taken(held, ana, at).Freed(at).TakeSnapshot(), store.Kept(held))
}

func TestTheSecondUnlockChangesNothing(t *testing.T) {
	tiles, _, store, useCase := world(t)
	locked(t, tiles, store)
	require.NoError(t, useCase.Execute(t.Context(), held))
	first := store.Kept(held)

	require.NoError(t, useCase.Execute(t.Context(), held))

	assert.Equal(t, first, store.Kept(held))
}

func TestAnUnlockOfALockNeverTakenKeepsItFreed(t *testing.T) {
	_, _, store, useCase := world(t)

	require.NoError(t, useCase.Execute(t.Context(), held))

	assert.Equal(t, locks.FreedUnseen(held, at).TakeSnapshot(), store.Kept(held))
}

func TestAnUnlockWaitsWhileAnArenaPlays(t *testing.T) {
	tiles, rows, store, useCase := world(t)
	locked(t, tiles, store)
	_, err := tiles.Blank(t.Context(), clicks.MapID("arena").On(clicks.TestBoard), []clicks.StartTile{}, nil,
		func(context.Context, clicks.Stage) (bool, error) { return true, nil })
	require.NoError(t, err)

	err = useCase.Execute(t.Context(), held)

	require.ErrorIs(t, err, clicks.ErrLocksOffMap)
	assert.False(t, store.Kept(held).Freed)
	assert.Len(t, rows.StoredLocks(), 2)
}
