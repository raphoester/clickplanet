package reset_map_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets/usecases/reset_map_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	at    = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	open  = locks.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e81"))
	freed = locks.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e82"))
	ana   = locks.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e81"))
)

type wiping struct{ wiped int }

func (w *wiping) Wipe(ctx context.Context, keep func(ctx context.Context) (bool, error)) (bool, error) {
	kept, err := keep(ctx)
	if kept && err == nil {
		w.wiped++
	}
	return kept, err
}

func seeded(t *testing.T) *locks.MemoryStore {
	t.Helper()
	store := locks.NewMemoryStore()
	require.NoError(t, store.Save(t.Context(), locks.Taken(open, ana, at), locks.Taken(freed, ana, at).Freed(at)))
	return store
}

func TestAResetFreesEveryOpenLock(t *testing.T) {
	store := seeded(t)
	tiles := &wiping{}
	reset, err := resets.New("season-2", at)
	require.NoError(t, err)
	useCase := reset_map_usecase.New(tiles, resets.NewMemoryStore(), store, cptime.NewFixedClock(at.Add(time.Hour)))

	wiped, err := useCase.Execute(t.Context(), reset)

	require.NoError(t, err)
	assert.True(t, wiped)
	assert.Equal(t, 1, tiles.wiped)
	assert.Equal(t, locks.Taken(open, ana, at).Freed(at.Add(time.Hour)).TakeSnapshot(), store.Kept(open))
	assert.Equal(t, locks.Taken(freed, ana, at).Freed(at).TakeSnapshot(), store.Kept(freed), "a freed lock keeps its time")
}

func TestAResetKeptAlreadyFreesNothing(t *testing.T) {
	store := seeded(t)
	kept := resets.NewMemoryStore()
	reset, err := resets.New("season-2", at)
	require.NoError(t, err)
	_, err = kept.Keep(t.Context(), reset)
	require.NoError(t, err)
	useCase := reset_map_usecase.New(&wiping{}, kept, store, cptime.NewFixedClock(at))

	wiped, err := useCase.Execute(t.Context(), reset)

	require.NoError(t, err)
	assert.False(t, wiped)
	assert.False(t, store.Kept(open).Freed)
}
