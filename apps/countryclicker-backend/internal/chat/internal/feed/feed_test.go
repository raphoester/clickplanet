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
	f.Publish(sent)

	require.Len(t, here, 1)
	assert.Equal(t, sent, <-here)
	assert.Empty(t, there)
}

func TestAListenerTooSlowIsDropped(t *testing.T) {
	f := feed.New()
	room := message.Room(uuid.New())
	messages, stop := f.Listen(room)
	defer stop()

	for range 100 {
		f.Publish(message.Snapshot{Room: room})
	}

	count := 0
	for range messages {
		count++
	}
	assert.Less(t, count, 100, "its channel closed")
}
