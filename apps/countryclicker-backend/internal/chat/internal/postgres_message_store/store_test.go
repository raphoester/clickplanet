package postgres_message_store_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/postgres_message_store"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg/cppgtest"
)

var server = &cppgtest.Server{}

func TestMain(m *testing.M) {
	server.Run(m)
}

var at = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

func open(t *testing.T) (postgres_message_store.Store, cppg.Conn) {
	t.Helper()
	db := server.CreateDatabase(t).OpenSchema(t, "chat", migrations.FS)
	return postgres_message_store.New(db), db
}

func sent(t *testing.T, store postgres_message_store.Store, room message.Room, text string, when time.Time) message.Snapshot {
	t.Helper()
	m := message.Snapshot{
		ID: message.ID(uuid.New()), Room: room, Sender: message.Guest(uuid.New()), Name: "Guest 4821", Text: text,
		SentAt: when,
	}
	require.NoError(t, store.Append(t.Context(), message.Record{Message: m, IP: "203.0.113.7", UserAgent: "Firefox"}))
	return m
}

func TestARoomsHistoryIsItsNewestMessagesOldestFirst(t *testing.T) {
	store, _ := open(t)
	room, other := message.Room(uuid.New()), message.Room(uuid.New())
	sent(t, store, room, "too old", at.Add(-31*24*time.Hour))
	sent(t, store, room, "pushed out", at.Add(time.Second))
	second := sent(t, store, room, "hi", at.Add(2*time.Second))
	third := sent(t, store, room, "gg", at.Add(3*time.Second))
	sent(t, store, other, "another room", at.Add(4*time.Second))

	history, err := store.History(t.Context(), room, at.Add(-30*24*time.Hour), 2)

	require.NoError(t, err)
	assert.Equal(t, []message.Snapshot{second, third}, history)
}

func TestAReportIsKeptOncePerGuestAndGoesWithItsMessage(t *testing.T) {
	store, db := open(t)
	m := sent(t, store, message.Room(uuid.New()), "bad words", at)
	reporter := message.Guest(uuid.New())
	report := message.Report{Message: m.ID, Reporter: reporter, At: at.Add(time.Minute)}

	first, err := store.Report(t.Context(), report)
	require.NoError(t, err)
	assert.Equal(t, message.Reported{Room: m.Room, Sender: m.Sender, First: true}, first)
	again, err := store.Report(t.Context(), report)
	require.NoError(t, err, "twice is once")
	assert.Equal(t, message.Reported{Room: m.Room, Sender: m.Sender}, again)
	var reports int
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), `SELECT count(*) FROM reports`).Scan(&reports))
	assert.Equal(t, 1, reports)

	deleted, err := store.DeleteBefore(t.Context(), at.Add(time.Second))
	require.NoError(t, err)
	assert.Equal(t, int64(1), deleted)
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), `SELECT count(*) FROM reports`).Scan(&reports))
	assert.Equal(t, 0, reports)
}

func TestAReportOfAMessageNotKeptIsRefused(t *testing.T) {
	store, _ := open(t)

	_, err := store.Report(t.Context(), message.Report{
		Message: message.ID(uuid.New()), Reporter: message.Guest(uuid.New()), At: at,
	})

	require.ErrorIs(t, err, message.ErrNotKept)
}

func TestARemovedMessageLeavesTheHistoryAndKeepsItsRow(t *testing.T) {
	store, db := open(t)
	room := message.Room(uuid.New())
	kept := sent(t, store, room, "hi", at)
	removed := sent(t, store, room, "bad words", at.Add(time.Second))
	doc, err := os.ReadFile("../../../../docs/chat.md")
	require.NoError(t, err)
	removal := between(t, string(doc), "```sql removal\n", "```")

	_, err = db.On(t.Context()).ExecContext(t.Context(), strings.ReplaceAll(removal, "…", removed.ID.String()))
	require.NoError(t, err)

	history, err := store.History(t.Context(), room, at.Add(-time.Hour), 200)
	require.NoError(t, err)
	assert.Equal(t, []message.Snapshot{kept}, history)
	var rows int
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), `SELECT count(*) FROM messages`).Scan(&rows))
	assert.Equal(t, 2, rows, "the row stays, as evidence")
}

func TestTheRemovalsAreReadInTheirOrderAfterTheLastOneTold(t *testing.T) {
	store, db := open(t)
	room := message.Room(uuid.New())
	first := sent(t, store, room, "one", at)
	second := sent(t, store, room, "two", at.Add(time.Second))
	for _, m := range []message.Snapshot{first, second} {
		_, err := db.On(t.Context()).ExecContext(t.Context(), `INSERT INTO removals (message) VALUES ($1)`, m.ID.String())
		require.NoError(t, err)
	}

	all, err := store.RemovalsAfter(t.Context(), 0)
	require.NoError(t, err)
	require.Len(t, all, 2)
	assert.Equal(t, []message.ID{first.ID, second.ID}, []message.ID{all[0].Message, all[1].Message})
	assert.Equal(t, room, all[0].Room)

	rest, err := store.RemovalsAfter(t.Context(), all[0].Seq)
	require.NoError(t, err)
	assert.Equal(t, []message.Removal{all[1]}, rest)

	deleted, err := store.DeleteBefore(t.Context(), at.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, int64(2), deleted)
	gone, err := store.RemovalsAfter(t.Context(), 0)
	require.NoError(t, err)
	assert.Empty(t, gone, "a removal goes with its message")
}

func TestTheDocsReportsQueryRunsAndNamesTheMessage(t *testing.T) {
	store, db := open(t)
	doc, err := os.ReadFile("../../../../docs/chat.md")
	require.NoError(t, err)
	query := between(t, string(doc), "```sql\n", "```")
	room := message.Room(uuid.New())
	m := sent(t, store, room, "bad words", at)
	reporter := message.Guest(uuid.New())
	_, err = store.Report(t.Context(), message.Report{Message: m.ID, Reporter: reporter, At: at})
	require.NoError(t, err)

	query = strings.TrimSuffix(strings.TrimSpace(query), ";")
	var (
		readRoom, sender, readReporter uuid.UUID
		text                           string
	)
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(),
		`SELECT room, sender, reporter, text FROM (`+query+`) AS read`,
	).Scan(&readRoom, &sender, &readReporter, &text))
	assert.Equal(t, uuid.UUID(room), readRoom)
	assert.Equal(t, uuid.UUID(m.Sender), sender)
	assert.Equal(t, uuid.UUID(reporter), readReporter)
	assert.Equal(t, "bad words", text)
}

func between(t *testing.T, text, open, closing string) string {
	t.Helper()
	start := strings.Index(text, open)
	require.GreaterOrEqual(t, start, 0, "no %q in the doc", open)
	rest := text[start+len(open):]
	end := strings.Index(rest, closing)
	require.GreaterOrEqual(t, end, 0, "no %q after it", closing)
	return rest[:end]
}
