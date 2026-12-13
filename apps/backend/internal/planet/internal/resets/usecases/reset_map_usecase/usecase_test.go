package reset_map_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets/usecases/reset_map_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	at      = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	open    = stakes.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e81"))
	settled = stakes.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e82"))
	ana     = stakes.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e81"))
)

type wiping struct{ wiped int }

func (w *wiping) Wipe(ctx context.Context, keep func(ctx context.Context) (bool, error)) (bool, error) {
	kept, err := keep(ctx)
	if kept && err == nil {
		w.wiped++
	}
	return kept, err
}

func seeded(t *testing.T) *stakes.MemoryStore {
	t.Helper()
	store := stakes.NewMemoryStore()
	done, err := stakes.Opened(settled, at).Settled("fr", 2, at)
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(),
		stakes.Opened(open, at).Placed(stakes.Bet{Account: ana, Epicentre: 1, Tiles: []uint32{1, 2}}, at), done))
	return store
}

func TestAResetVoidsEveryOpenStakeAndMovesNothing(t *testing.T) {
	store := seeded(t)
	tiles := &wiping{}
	reset, err := resets.New("season-2", at)
	require.NoError(t, err)
	useCase := reset_map_usecase.New(tiles, resets.NewMemoryStore(), store, cptime.NewFixedClock(at.Add(time.Hour)))

	wiped, err := useCase.Execute(t.Context(), reset)

	require.NoError(t, err)
	assert.True(t, wiped)
	assert.Equal(t, 1, tiles.wiped)
	assert.Equal(t, stakes.Voided, store.Kept(open).State)
	assert.Equal(t, at.Add(time.Hour), store.Kept(open).ChangedAt)
	assert.Equal(t, stakes.Settled, store.Kept(settled).State, "a settled stake stays settled")
}

func TestAResetKeptAlreadyVoidsNothing(t *testing.T) {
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
	assert.Equal(t, stakes.Open, store.Kept(open).State)
}
