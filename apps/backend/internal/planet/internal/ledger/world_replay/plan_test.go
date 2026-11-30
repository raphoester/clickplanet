package world_replay_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/world_replay"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
)

func TestAReplayReadsItsSeasonByThePrimaryKeyAndNotTheSeasonsBefore(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "planet", migrations.FS)
	_, err := db.On(t.Context()).ExecContext(t.Context(), `
		INSERT INTO ledger_events (position, map, board, kind, tile, scope, country, previous, taken_at, payload)
		SELECT n, 'world', 1, CASE n % 10 WHEN 0 THEN 'spread' ELSE 'take' END::ledger_event_kind, n % 260503 + 1, NULL,
			'fr', 'de', $1::timestamptz + n * interval '1 second',
			CASE n % 10 WHEN 0 THEN jsonb_build_object('taken', jsonb_build_array(jsonb_build_object('tile', 1, 'owner', 'de'))) END
		FROM generate_series(0, 199999) n`, painted)
	require.NoError(t, err)
	_, err = db.On(t.Context()).ExecContext(t.Context(), `VACUUM ANALYZE ledger_events`)
	require.NoError(t, err)

	rows, err := db.On(t.Context()).QueryContext(t.Context(), "EXPLAIN "+world_replay.Events, 150000, painted)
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

	assert.Contains(t, plan, "Index Cond: (\"position\" >= ", plan)
	assert.NotContains(t, plan, "Seq Scan", plan)
	assert.NotContains(t, plan, "Sort", plan)
}
