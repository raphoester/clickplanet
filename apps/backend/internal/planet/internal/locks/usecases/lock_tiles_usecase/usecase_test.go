package lock_tiles_usecase_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/lock_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	held  = locks.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e41"))
	ana   = locks.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e41"))
	bob   = locks.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e42"))
	at    = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	board = clicks.BoardName("test-board")
)

type world struct {
	tiles   *inmemory_tile_storage.Storage
	rows    *inmemory_tile_storage.MemoryPersistence
	store   *locks.MemoryStore
	useCase lock_tiles_usecase.UseCase
}

func newWorld(t *testing.T) world {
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
	store := locks.NewMemoryStore()
	desk := locks.Desk{Mutex: &sync.Mutex{}, Store: store, Clock: cptime.NewFixedClock(at)}
	return world{tiles: tiles, rows: rows, store: store, useCase: lock_tiles_usecase.UseCase{Desk: desk, Tiles: tiles}}
}

func TestALockFreezesTheTilesAndIsKeptOnceTheyAreFlushed(t *testing.T) {
	w := newWorld(t)

	err := w.useCase.Execute(t.Context(), lock_tiles_usecase.In{Lock: held, Holder: ana, Board: board, Tiles: []uint32{2, 1}})

	require.NoError(t, err)
	assert.Equal(t, map[uint32]clicks.LockID{1: held, 2: held}, w.rows.StoredLocks())
	assert.Equal(t, locks.Taken(held, ana, at).TakeSnapshot(), w.store.Kept(held))
}

func TestTheSameLockTwiceChangesNothing(t *testing.T) {
	w := newWorld(t)
	in := lock_tiles_usecase.In{Lock: held, Holder: ana, Board: board, Tiles: []uint32{1, 2}}
	require.NoError(t, w.useCase.Execute(t.Context(), in))

	require.NoError(t, w.useCase.Execute(t.Context(), in))

	assert.Len(t, w.rows.StoredLocks(), 2)
	require.ErrorIs(t, w.useCase.Execute(t.Context(), lock_tiles_usecase.In{Lock: held, Holder: bob, Board: board, Tiles: []uint32{1, 2}}),
		locks.ErrOtherHolder)
}

func TestALockOfATileNotHeldIsRefusedAndKeepsNothing(t *testing.T) {
	w := newWorld(t)

	err := w.useCase.Execute(t.Context(), lock_tiles_usecase.In{Lock: held, Holder: ana, Board: board, Tiles: []uint32{1, 5}})

	require.ErrorIs(t, err, clicks.ErrNotHeld)
	assert.Empty(t, w.rows.StoredLocks())
	_, found, err := w.store.Lock(t.Context(), held)
	require.NoError(t, err)
	assert.False(t, found)
}

func TestALockAfterItsUnlockIsRefused(t *testing.T) {
	w := newWorld(t)
	require.NoError(t, w.store.Save(t.Context(), locks.FreedUnseen(held, at)))

	err := w.useCase.Execute(t.Context(), lock_tiles_usecase.In{Lock: held, Holder: ana, Board: board, Tiles: []uint32{1}})

	require.ErrorIs(t, err, locks.ErrFreed)
	assert.Empty(t, w.rows.StoredLocks())
}

func TestALockOfNoTileIsRefused(t *testing.T) {
	w := newWorld(t)

	err := w.useCase.Execute(t.Context(), lock_tiles_usecase.In{Lock: held, Holder: ana, Board: board, Tiles: []uint32{}})

	require.ErrorIs(t, err, locks.ErrInvalid)
}

func TestNoLockIsTakenWhileAnArenaPlays(t *testing.T) {
	w := newWorld(t)
	_, err := w.tiles.Blank(t.Context(), clicks.MapID("arena").On(clicks.TestBoard), []clicks.StartTile{}, nil,
		func(context.Context, clicks.Stage) (bool, error) { return true, nil })
	require.NoError(t, err)

	err = w.useCase.Execute(t.Context(), lock_tiles_usecase.In{Lock: held, Holder: ana, Board: board, Tiles: []uint32{1}})

	require.ErrorIs(t, err, clicks.ErrLocksOffMap)
}
