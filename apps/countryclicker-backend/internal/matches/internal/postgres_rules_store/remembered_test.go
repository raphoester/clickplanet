package postgres_rules_store_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/postgres_rules_store"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

type counting struct {
	source rules.Store
	reads  int
}

func (c *counting) InForce(ctx context.Context) (rules.Rules, error) {
	c.reads++
	return c.source.InForce(ctx) //nolint:wrapcheck // a test's pass-through.
}

func TestATypoInTheRulesRowLeavesTheLastValidRulesInForce(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "matches", migrations.FS)
	at := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	var logs bytes.Buffer
	source := &counting{source: postgres_rules_store.New(db)}
	store := postgres_rules_store.Remembering(source, func() time.Time { return at }, slog.New(slog.NewTextHandler(&logs, nil)))
	valid, err := store.InForce(t.Context())
	require.NoError(t, err)

	_, err = db.On(t.Context()).ExecContext(t.Context(), `UPDATE rules SET enemy_click_cost = 100`)
	require.NoError(t, err)
	again, err := store.InForce(t.Context())
	require.NoError(t, err)
	assert.Equal(t, valid, again)
	assert.Equal(t, 1, source.reads, "a read within a few seconds of the last asks postgres nothing")

	at = at.Add(6 * time.Second)
	kept, err := store.InForce(t.Context())
	require.NoError(t, err, "a row that is not playable refuses no Play")
	assert.Equal(t, valid, kept)
	assert.Contains(t, logs.String(), "level=ERROR")
	assert.Contains(t, logs.String(), "on enemy land")

	_, err = db.On(t.Context()).ExecContext(t.Context(), `UPDATE rules SET enemy_click_cost = 2, seats = 8, seats_per_nation = 2`)
	require.NoError(t, err)
	at = at.Add(6 * time.Second)
	fixed, err := store.InForce(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 4, fixed.Nations())
}

func TestWithNoValidRulesYetABadRowIsAnError(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "matches", migrations.FS)
	_, err := db.On(t.Context()).ExecContext(t.Context(), `UPDATE rules SET enemy_click_cost = 100`)
	require.NoError(t, err)
	store := postgres_rules_store.Remembering(postgres_rules_store.New(db), time.Now, slog.New(slog.DiscardHandler))

	_, err = store.InForce(t.Context())

	require.Error(t, err)
}
