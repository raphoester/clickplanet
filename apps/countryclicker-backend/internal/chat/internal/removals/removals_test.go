package removals_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/chat/internal/feed"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/postgres_message_store"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/removals"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg/cppgtest"
)

var server = &cppgtest.Server{}

func TestMain(m *testing.M) {
	server.Run(m)
}

var at = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

func TestTheOpenPagesOfARoomAreToldOfARemovalMadeAfterTheBoot(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "chat", migrations.FS)
	store := postgres_message_store.New(db)
	room := message.Room(uuid.New())
	sentIn := func(text string) message.ID {
		id := message.ID(uuid.New())
		require.NoError(t, store.Append(t.Context(), message.Record{Message: message.Snapshot{
			ID: id, Room: room, Sender: message.Guest(uuid.New()), Name: "Guest 4821", Text: text, SentAt: at,
		}}))
		return id
	}
	remove := func(id message.ID) {
		_, err := db.On(t.Context()).ExecContext(t.Context(), `INSERT INTO removals (message) VALUES ($1)`, id.String())
		require.NoError(t, err)
	}
	before, after := sentIn("removed before the boot"), sentIn("removed after it")
	remove(before)
	rooms := feed.New()
	listening, stop := rooms.Listen(room)
	defer stop()
	runner := removals.NewRunner(store, rooms, time.Hour, slog.New(slog.DiscardHandler))

	told := runner.Tell(t.Context(), removals.Told{})
	assert.Empty(t, listening, "the history leaves it out already")

	remove(after)
	told = runner.Tell(t.Context(), told)

	require.Len(t, listening, 1)
	removed, isRemoval := (<-listening).Removed()
	require.True(t, isRemoval)
	assert.Equal(t, after, removed)

	runner.Tell(t.Context(), told)
	assert.Empty(t, listening, "told once")
}
