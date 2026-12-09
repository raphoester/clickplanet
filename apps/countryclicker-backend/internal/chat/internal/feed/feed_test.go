package feed_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/chat/internal/feed"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
)

func TestAMessageReachesTheListenersOfItsRoomOnly(t *testing.T) {
	f := feed.New()
	room, other := message.Room(uuid.New()), message.Room(uuid.New())
	here, stop := f.Listen(room)
	defer stop()
	there, stopThere := f.Listen(other)
	defer stopThere()

	sent := message.Snapshot{ID: message.ID(uuid.New()), Room: room, Text: "gg"}
	f.Publish(feed.MessageSent(sent))

	require.Len(t, here, 1)
	heard, isMessage := (<-here).Message()
	require.True(t, isMessage)
	assert.Equal(t, sent, heard)
	assert.Empty(t, there)
}

func TestARemovalReachesTheListenersOfItsRoomOnly(t *testing.T) {
	f := feed.New()
	room, other := message.Room(uuid.New()), message.Room(uuid.New())
	here, stop := f.Listen(room)
	defer stop()
	there, stopThere := f.Listen(other)
	defer stopThere()

	removed := message.ID(uuid.New())
	f.Publish(feed.MessageRemoved(room, removed))

	require.Len(t, here, 1)
	update := <-here
	heard, isRemoval := update.Removed()
	require.True(t, isRemoval)
	assert.Equal(t, removed, heard)
	_, isMessage := update.Message()
	assert.False(t, isMessage)
	assert.Empty(t, there)
}

func TestAListenerTooSlowIsDropped(t *testing.T) {
	f := feed.New()
	room := message.Room(uuid.New())
	updates, stop := f.Listen(room)
	defer stop()

	for range 100 {
		f.Publish(feed.MessageSent(message.Snapshot{Room: room}))
	}

	count := 0
	for range updates {
		count++
	}
	assert.Less(t, count, 100, "its channel closed")
}
