package postgres_archive_store_test

import (
	"bufio"
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/postgres_archive_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var (
	server    cppgtest.Server
	seasonTwo = time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
)

func TestMain(m *testing.M) { server.Run(m) }

func record(t *testing.T, db *cppg.Postgres) {
	t.Helper()
	_, err := db.On(t.Context()).ExecContext(t.Context(), `
		INSERT INTO ledger_events (position, map, board, kind, tile, scope, account, country, previous, taken_at, payload, forgotten)
		VALUES
			(0, 'world', 1, 'take', 7, NULL, '01a1fb0e-12b0-7833-9d6c-44f9f70a702f', 'fr', '', $1, NULL, false),
			(1, 'world', 1, 'spread', 0, NULL, NULL, 'de', '', $2, '{"taken": [{"tile": 8, "owner": "fr"}]}', true),
			(2, 'world', 1, 'take', 9, NULL, NULL, 'it', 'de', $3, NULL, false),
			(3, 'world', 1, 'take', 9, NULL, NULL, 'pl', 'it', $4, NULL, false)`,
		seasonTwo.Add(-48*time.Hour), seasonTwo.Add(-47*time.Hour), seasonTwo.Add(time.Hour), seasonTwo.Add(2*time.Hour))
	require.NoError(t, err)
}

func rows(t *testing.T, db *cppg.Postgres) []string {
	t.Helper()
	read, err := db.On(t.Context()).QueryContext(t.Context(),
		`SELECT to_jsonb(e)::text FROM ledger_events e ORDER BY position`)
	require.NoError(t, err)
	defer func() { _ = read.Close() }()
	var all []string
	for read.Next() {
		var row string
		require.NoError(t, read.Scan(&row))
		all = append(all, row)
	}
	require.NoError(t, read.Err())
	return all
}

func TestADumpedSpanLoadsBackIntoTheLedgerAsItWas(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "planet", migrations.FS)
	record(t, db)
	store := postgres_archive_store.New(db)
	before := rows(t, db)

	var file bytes.Buffer
	dumped, err := store.Dump(t.Context(), ledger.Span{From: 0, Before: 2}, &file)
	require.NoError(t, err)
	require.NoError(t, store.Delete(t.Context(), ledger.Span{From: 0, Before: 2}))
	assert.Len(t, rows(t, db), 2, "a delete keeps the rows after its span")
	lines := bufio.NewScanner(&file)
	for lines.Scan() {
		_, err := db.On(t.Context()).ExecContext(t.Context(),
			`INSERT INTO ledger_events SELECT (jsonb_populate_record(NULL::ledger_events, $1::jsonb)).*`, lines.Text())
		require.NoError(t, err)
	}

	assert.Equal(t, int64(2), dumped)
	assert.Equal(t, before, rows(t, db), "the account, the payload and forgotten come back")
}

func TestTheRowsBeforeAResetAreCountedFoundAndHeldByTheirFile(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "planet", migrations.FS)
	record(t, db)
	_, err := db.On(t.Context()).ExecContext(t.Context(), `INSERT INTO map_resets (id, at) VALUES ('season-2', $1)`, seasonTwo)
	require.NoError(t, err)
	_, err = db.On(t.Context()).ExecContext(t.Context(), `INSERT INTO ledger_head (head) VALUES (3)`)
	require.NoError(t, err)
	store := postgres_archive_store.New(db)

	before, err := store.Before(t.Context(), seasonTwo)
	require.NoError(t, err)
	head, err := store.Head(t.Context())
	require.NoError(t, err)
	bound, err := store.Bound(t.Context())
	require.NoError(t, err)
	assert.Equal(t, ledger.Position(2), before)
	assert.Equal(t, ledger.Position(3), head)
	assert.Equal(t, ledger.Position(0), bound, "no order yet")

	require.NoError(t, store.Order(t.Context(), archives.Order{Reset: "season-2", Before: before, At: seasonTwo}))
	require.NoError(t, store.Order(t.Context(), archives.Order{Reset: "season-2", Before: 3, At: seasonTwo}))
	require.NoError(t, store.Keep(t.Context(), archives.File{Span: ledger.Span{From: 0, Before: 1}, Key: "k", Rows: 1}))
	require.NoError(t, store.Delete(t.Context(), ledger.Span{From: 0, Before: 1}))

	bound, err = store.Bound(t.Context())
	require.NoError(t, err)
	first, left, err := store.First(t.Context(), bound)
	require.NoError(t, err)
	count, err := store.Count(t.Context(), bound)
	require.NoError(t, err)
	held, kept, err := store.Holding(t.Context(), 0)
	require.NoError(t, err)
	_, keptPast, err := store.Holding(t.Context(), 1)
	require.NoError(t, err)

	assert.Equal(t, ledger.Position(2), bound, "the first order kept for a reset stays")
	assert.True(t, left)
	assert.Equal(t, ledger.Position(1), first)
	assert.Equal(t, archives.Count{Before: 2, Left: 1, Archived: 1}, count)
	assert.True(t, kept)
	assert.Equal(t, archives.File{Span: ledger.Span{From: 0, Before: 1}, Key: "k", Rows: 1}, held)
	assert.False(t, keptPast, "a file holds no position at or past its end")
}
