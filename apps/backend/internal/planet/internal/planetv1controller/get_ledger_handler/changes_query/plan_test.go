package changes_query_test

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras/postgres_era_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_positions"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_ledger_handler/changes_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var server cppgtest.Server

func TestMain(m *testing.M) { server.Run(m) }

func TestBothPagesSeekByPositionAndSortOnlyWithinEachEvent(t *testing.T) {
	db := server.OpenNewSchema(t, "planet", migrations.FS)
	// The last hour contains 24,000 events. The ledger head is well before both pages.
	until := at.Add(time.Hour)
	since := at
	_, err := db.On(t.Context()).ExecContext(t.Context(), `
		INSERT INTO ledger_events (position, map, board, kind, tile, scope, country, previous, taken_at)
		SELECT n, 'world', 1, 'take'::ledger_event_kind, n + 1, '203.0.113.7', 'fr', 'de',
			$1::timestamptz - (200000 - n) * interval '150 milliseconds'
		FROM generate_series(0, 199999) n`, until)
	require.NoError(t, err)
	for _, statement := range []string{
		`INSERT INTO ledger_head (singleton, head) VALUES (true, 40000) ON CONFLICT (singleton) DO UPDATE SET head = 40000`,
		`VACUUM ANALYZE ledger_events`,
	} {
		_, err := db.On(t.Context()).ExecContext(t.Context(), statement)
		require.NoError(t, err)
	}

	// Count actual reads in this transaction. EXPLAIN alone would miss a first page given position zero.
	query := changes_query.NewPostgresQuery(db, cptime.NewFixedClock(until), postgres_era_store.New(db))
	var next string
	err = db.InTx(t.Context(), func(ctx context.Context) error {
		first, err := query.Ledger(ctx, since, until, "")
		require.NoError(t, err)
		require.Len(t, first.GetChanges(), changes_query.PageEvents)
		next = first.GetNextPage()
		require.NotEmpty(t, next)
		second, err := query.Ledger(ctx, since, until, next)
		require.NoError(t, err)
		require.Len(t, second.GetChanges(), 24000-changes_query.PageEvents)
		require.Empty(t, second.GetNextPage())

		var sequential, indexed int64
		err = db.On(ctx).QueryRowContext(ctx, `
			SELECT seq_tup_read, idx_tup_fetch FROM pg_stat_xact_user_tables
			WHERE relid = 'ledger_events'::regclass`).Scan(&sequential, &indexed)
		require.NoError(t, err)
		assert.Zero(t, sequential)
		// Allow the one-minute overlap and the binary search probes.
		assert.GreaterOrEqual(t, indexed, int64(24000))
		assert.Less(t, indexed, int64(25000))
		return nil
	})
	require.NoError(t, err)

	start, err := postgres_ledger_positions.From(t.Context(), db.On(t.Context()), since)
	require.NoError(t, err)
	cursor, err := strconv.ParseInt(next, 10, 64)
	require.NoError(t, err)
	checkPagePlan(t, db, since, until, int64(start))
	checkPagePlan(t, db, since, until, cursor)
}

func checkPagePlan(t *testing.T, db cppg.Conn, since, until time.Time, start int64) {
	t.Helper()
	rows, err := db.On(t.Context()).QueryContext(t.Context(), "EXPLAIN "+changes_query.Changes, since, until, start,
		changes_query.PageEvents, "world", 1)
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
	assert.Contains(t, plan, fmt.Sprintf(`"position" >= '%d'::bigint`, start), plan)
	assert.NotContains(t, plan, "Seq Scan on ledger_events", plan)
	assert.Contains(t, plan, "Incremental Sort", plan)
}
