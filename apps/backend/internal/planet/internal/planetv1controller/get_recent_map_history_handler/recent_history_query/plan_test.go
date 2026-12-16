package recent_history_query_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_recent_map_history_handler/recent_history_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func TestEachRangeUsesThePrimaryKeyAndNotTheWholeLedger(t *testing.T) {
	db := server.OpenNewSchema(t, "planet", migrations.FS)
	for _, statement := range []string{
		`INSERT INTO ledger_events (position, map, board, kind, tile, scope, country, previous, taken_at)
		SELECT n, 'world', 1, 'take'::ledger_event_kind, n % 260503 + 1, '203.0.113.7', 'fr', 'de', now() - (200000 - n) * interval '1 second'
		FROM generate_series(0, 199999) n`,
		`VACUUM ANALYZE ledger_events`,
	} {
		_, err := db.On(t.Context()).ExecContext(t.Context(), statement)
		require.NoError(t, err)
	}

	checkRange(t, db, recent_history_query.Events)
	checkRange(t, db, recent_history_query.FirstForgotten)
}

func checkRange(t *testing.T, db cppg.Conn, query string) {
	t.Helper()
	rows, err := db.On(t.Context()).QueryContext(t.Context(), "EXPLAIN "+query, 150000, 150320)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	var lines []string
	for rows.Next() {
		var line string
		require.NoError(t, rows.Scan(&line))
		lines = append(lines, line)
	}
	require.NoError(t, rows.Err())
	plan := strings.Join(lines, "\n")

	assert.Contains(t, plan, "ledger_events_pkey", plan)
	assert.NotContains(t, plan, "Seq Scan on ledger_events", plan)
	assert.NotContains(t, plan, "Sort", plan)
}
