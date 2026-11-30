package postgres_ledger_positions_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_positions"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var (
	server cppgtest.Server
	reset  = time.Date(2026, 11, 28, 21, 15, 0, 0, time.UTC)
)

func TestMain(m *testing.M) { server.Run(m) }

func record(t *testing.T, db *cppg.Postgres, at map[int64]time.Time) {
	t.Helper()
	for position, takenAt := range at {
		_, err := db.On(t.Context()).ExecContext(t.Context(), `
			INSERT INTO ledger_events (position, map, board, kind, tile, scope, country, previous, taken_at)
			VALUES ($1, 'world', 1, 'take', 1, NULL, 'fr', '', $2)`, position, takenAt)
		require.NoError(t, err)
	}
}

func TestAReadFromAResetStartsBeforeItsFirstEventAndAReadUntilEndsAfterItsLast(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "planet", migrations.FS)
	record(t, db, map[int64]time.Time{
		0: reset.Add(-48 * time.Hour), 1: reset.Add(-47 * time.Hour), 2: reset.Add(-30 * time.Minute),
		3: reset.Add(-time.Second), 4: reset.Add(-time.Millisecond), 5: reset, 7: reset.Add(time.Hour),
		8: reset.Add(time.Hour - 10*time.Millisecond), 9: reset.Add(3 * time.Hour),
	})

	from, err := postgres_ledger_positions.From(t.Context(), db.On(t.Context()), reset)
	require.NoError(t, err)
	until, err := postgres_ledger_positions.Until(t.Context(), db.On(t.Context()), reset.Add(time.Hour))
	require.NoError(t, err)
	beforeAny, err := postgres_ledger_positions.From(t.Context(), db.On(t.Context()), time.Time{})
	require.NoError(t, err)

	assert.Equal(t, ledger.Position(3), from, "an ended season's events are skipped, a minute's are kept for the time to cut")
	assert.Equal(t, ledger.Position(9), until, "8 is out of order with 7 by milliseconds, and still read")
	assert.Equal(t, ledger.Position(0), beforeAny)
}

func TestAnEmptyLedgerIsReadFromItsStart(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "planet", migrations.FS)

	from, err := postgres_ledger_positions.From(t.Context(), db.On(t.Context()), reset)
	require.NoError(t, err)

	assert.Equal(t, ledger.Position(0), from)
}

func TestTheSearchReadsThePrimaryKeyAlone(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "planet", migrations.FS)
	_, err := db.On(t.Context()).ExecContext(t.Context(), `
		INSERT INTO ledger_events (position, map, board, kind, tile, scope, country, previous, taken_at)
		SELECT n, 'world', 1, 'take', n % 260503 + 1, NULL, 'fr', 'de', $1::timestamptz + n * interval '1 second'
		FROM generate_series(0, 199999) n`, reset)
	require.NoError(t, err)
	_, err = db.On(t.Context()).ExecContext(t.Context(), `VACUUM ANALYZE ledger_events`)
	require.NoError(t, err)

	from, err := postgres_ledger_positions.From(t.Context(), db.On(t.Context()), reset.Add(150000*time.Second))
	require.NoError(t, err)
	assert.Equal(t, ledger.Position(150000-60), from)

	rows, err := db.On(t.Context()).QueryContext(t.Context(),
		`EXPLAIN SELECT position, taken_at FROM ledger_events WHERE position >= $1 ORDER BY position LIMIT 1`, 100000)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	var plan []string
	for rows.Next() {
		var line string
		require.NoError(t, rows.Scan(&line))
		plan = append(plan, line)
	}
	require.NoError(t, rows.Err())
	assert.Contains(t, strings.Join(plan, "\n"), "ledger_events_pkey")
}
