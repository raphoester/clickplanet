package world_replay_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras/postgres_era_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/world_replay"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func seedSeason(t testing.TB) *cppg.Postgres {
	t.Helper()
	db := server.OpenNewSchema(t, "planet", migrations.FS)
	_, err := db.On(t.Context()).ExecContext(t.Context(), `
		INSERT INTO ledger_events (position, map, board, kind, tile, scope, country, previous, taken_at, payload)
		SELECT n, 'world', 1, CASE n % 10 WHEN 0 THEN 'spread' ELSE 'take' END::ledger_event_kind, n % 260503 + 1, NULL,
			'fr', 'de', $1::timestamptz + n * interval '1 second',
			CASE n % 10 WHEN 0 THEN jsonb_build_object('taken', jsonb_build_array(jsonb_build_object('tile', 1, 'owner', 'de'))) END
		FROM generate_series(0, 199999) n`, painted)
	require.NoError(t, err)
	_, err = db.On(t.Context()).ExecContext(t.Context(), `VACUUM ANALYZE ledger_events`)
	require.NoError(t, err)
	return db
}

func TestAReplayReadsItsSeasonByThePrimaryKeyAndNotTheSeasonsBefore(t *testing.T) {
	db := seedSeason(t)
	start := painted.Add(150000 * time.Second)
	end := start.Add(time.Hour)
	_, err := db.On(t.Context()).ExecContext(t.Context(), "INSERT INTO map_resets (id, at) VALUES ('new-season', $1)", start)
	require.NoError(t, err)
	world := world_replay.NewPostgresReplay(db, postgres_era_store.New(db), noCarries{})
	history, err := ledger.NewHistory(start, end, time.Hour, clicks.WorldStage, func(ledger.Frame) error { return nil })
	require.NoError(t, err)
	err = db.InTx(t.Context(), func(ctx context.Context) error {
		read := func() int64 {
			var rows int64
			require.NoError(t, db.On(ctx).QueryRowContext(ctx, `
				SELECT seq_tup_read + idx_tup_fetch FROM pg_stat_xact_user_tables
				WHERE relid = 'ledger_events'::regclass`).Scan(&rows))
			return rows
		}
		before := read()
		plan, err := world.Plan(ctx, start, end)
		require.NoError(t, err)
		span, err := world.Replay(ctx, plan, end, history)
		require.NoError(t, err)
		assert.Equal(t, ledger.Span{From: 150000, Before: 153600}, span)
		// Allow one minute of overlap at each end and the probes for both positions.
		fetched := read() - before
		assert.GreaterOrEqual(t, fetched, int64(3600))
		assert.Less(t, fetched, int64(3800))
		return nil
	})
	require.NoError(t, err)
	rows, err := db.On(t.Context()).QueryContext(t.Context(), "EXPLAIN "+world_replay.Events, 149940, 153660)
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
	assert.Contains(t, plan, "\"position\" >= ", plan)
	assert.Contains(t, plan, "\"position\" < ", plan)
	assert.NotContains(t, plan, "Seq Scan", plan)
	assert.NotContains(t, plan, "Sort", plan)
}

// Include streaming and scanning all 200,000 rows as well as reconstructing
// the board. Leave planning and the live map out of the timed loop.
func BenchmarkUndoFromPostgres(b *testing.B) {
	db := seedSeason(b)
	caller := ledger.Caller{Scope: "203.0.113.7"}
	_, err := db.On(b.Context()).ExecContext(b.Context(), `UPDATE ledger_events SET scope = $1 WHERE position % 100 = 1`, caller.Scope)
	require.NoError(b, err)
	world := world_replay.NewPostgresReplay(db, postgres_era_store.New(db), noCarries{})
	now := painted.Add(72 * time.Hour)
	plan, err := world.Plan(b.Context(), now, now)
	require.NoError(b, err)
	b.ReportAllocs()
	for b.Loop() {
		read, err := world.Replay(b.Context(), plan, now, ledger.NewUndoing(caller, plan.Eras[0].Stage()))
		if err != nil || read.Before != 200_000 {
			b.Fatalf("replayed %v: %v", read, err)
		}
	}
}
