package inprocess_lobby_feed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/inprocess_lobby_feed"
)

func TestEveryListenerHearsEveryFactInOrder(t *testing.T) {
	feed := inprocess_lobby_feed.New()
	first, stopFirst := feed.Listen()
	defer stopFirst()
	second, stopSecond := feed.Listen()
	defer stopSecond()
	id := lobby.NewID()

	feed.Tell(lobby.LockingStarted{Lobby: id, Version: 2}, lobby.ReadyCleared{Lobby: id, Version: 3})

	for _, facts := range []<-chan lobby.Fact{first, second} {
		assert.Equal(t, lobby.Fact(lobby.LockingStarted{Lobby: id, Version: 2}), <-facts)
		assert.Equal(t, lobby.Fact(lobby.ReadyCleared{Lobby: id, Version: 3}), <-facts)
	}
}

func TestASlowListenerIsDropped(t *testing.T) {
	feed := inprocess_lobby_feed.New()
	facts, stop := feed.Listen()
	defer stop()

	for range 300 {
		feed.Tell(lobby.ReadyCleared{})
	}

	count := 0
	for range facts {
		count++
	}
	require.Equal(t, 256, count, "the channel closed after its backlog")
}
