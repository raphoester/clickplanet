package log_keep_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms/log_keep"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms/prom_keep"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpprom"
)

func TestAKeepIsLoggedAndMeasuredWithItsTime(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	registry := cpprom.NewRegistry()
	store := rooms.NewMemoryStore()
	kept := log_keep.New(prom_keep.New(store, registry), logger)

	require.NoError(t, kept.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{{}}, Gone: []match.ID{{}, {}}}))

	assert.Contains(t, logs.String(), "level=DEBUG")
	assert.Contains(t, logs.String(), `msg="kept the rooms"`)
	assert.Contains(t, logs.String(), "took=")
	assert.Contains(t, logs.String(), "matches=1")
	assert.Contains(t, logs.String(), "gone=2")
	count, found := cpprom.Read(registry, "rooms_keep_seconds", map[string]string{"outcome": "kept"})
	require.True(t, found)
	assert.InDelta(t, 1, count, 0)

	logs.Reset()
	store.Fail()
	require.ErrorIs(t, kept.Keep(t.Context(), rooms.Batch{}), rooms.ErrStoreDown)

	assert.Contains(t, logs.String(), "level=ERROR")
	assert.Contains(t, logs.String(), `msg="failed to keep the rooms, retrying next time"`)
	assert.Contains(t, logs.String(), "took=")
	count, found = cpprom.Read(registry, "rooms_keep_seconds", map[string]string{"outcome": "failed"})
	require.True(t, found)
	assert.InDelta(t, 1, count, 0)
}
