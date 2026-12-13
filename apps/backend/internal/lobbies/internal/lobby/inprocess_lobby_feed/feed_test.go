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

	id := lobby.NewID()
	for version := range uint64(300) {
		feed.Tell(lobby.ReadyCleared{Lobby: id, Version: version + 1})
	}

	count := 0
	for range facts {
		count++
	}
	require.Equal(t, 256, count, "the channel closed after its backlog")
}

func TestAVersionToldEarlyWaitsForTheOneBefore(t *testing.T) {
	feed := inprocess_lobby_feed.New()
	facts, stop := feed.Listen()
	defer stop()
	id := lobby.NewID()
	feed.Tell(lobby.Opened{Lobby: lobby.Snapshot{ID: id, Version: 1}})

	feed.Tell(lobby.Kicked{Lobby: id, Version: 3}, lobby.ReadyCleared{Lobby: id, Version: 3})
	feed.Tell(lobby.ReadyMarked{Lobby: id, Version: 2})
	feed.Tell(lobby.ReadyMarked{Lobby: id, Version: 2})

	assert.Equal(t, []lobby.Fact{
		lobby.Opened{Lobby: lobby.Snapshot{ID: id, Version: 1}},
		lobby.ReadyMarked{Lobby: id, Version: 2},
		lobby.Kicked{Lobby: id, Version: 3},
		lobby.ReadyCleared{Lobby: id, Version: 3},
	}, heard(facts), "a version told twice is told once")
}

func TestALobbyWaitsForAMissingVersionOnlySoLong(t *testing.T) {
	feed := inprocess_lobby_feed.New()
	facts, stop := feed.Listen()
	defer stop()
	id := lobby.NewID()
	feed.Tell(lobby.ReadyMarked{Lobby: id, Version: 1})

	for version := range uint64(17) {
		feed.Tell(lobby.ReadyMarked{Lobby: id, Version: version + 3})
	}

	assert.Len(t, heard(facts), 18, "version 2 never came: the page reads the lobby again on the gap")
}

func TestALobbyThatEndedIsForgotten(t *testing.T) {
	feed := inprocess_lobby_feed.New()
	facts, stop := feed.Listen()
	defer stop()
	id := lobby.NewID()
	feed.Tell(lobby.BattleCancelled{Lobby: id, Version: 7})

	feed.Tell(lobby.ReadyMarked{Lobby: id, Version: 3})

	assert.Len(t, heard(facts), 2, "a lobby heard of anew starts its order again")
}

func heard(facts <-chan lobby.Fact) []lobby.Fact {
	var all []lobby.Fact
	for {
		select {
		case fact := <-facts:
			all = append(all, fact)
		default:
			return all
		}
	}
}
