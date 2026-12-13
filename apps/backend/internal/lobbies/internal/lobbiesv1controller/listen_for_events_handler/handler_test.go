package listen_for_events_handler_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/inprocess_lobby_feed"
)

type stream struct {
	mu   sync.Mutex
	sent []*lobbiesv1.LobbyEvent
}

func (s *stream) Send(event *lobbiesv1.LobbyEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent = append(s.sent, event)
	return nil
}

func (s *stream) events() []*lobbiesv1.LobbyEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*lobbiesv1.LobbyEvent(nil), s.sent...)
}

func TestTheStreamOpensWithAHeartbeatThenTellsEachFact(t *testing.T) {
	feed := inprocess_lobby_feed.New()
	sent := &stream{}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error)
	go func() { done <- listen_for_events_handler.New(feed, time.Hour).Listen(ctx, sent) }()
	require.Eventually(t, func() bool { return len(sent.events()) == 1 }, time.Second, 5*time.Millisecond)
	id := lobby.NewID()

	feed.Tell(lobby.BetShort{Lobby: id, Version: 4, Account: lobby.AccountID{15: 1}, Count: 9, Held: 5})

	require.Eventually(t, func() bool { return len(sent.events()) == 2 }, time.Second, 5*time.Millisecond)
	cancel()
	require.NoError(t, <-done)
	assert.NotNil(t, sent.events()[0].GetHeartbeat())
	assert.Equal(t, &lobbiesv1.BetShort{
		LobbyId: id.String(), Version: 4, AccountId: "00000000-0000-0000-0000-000000000001", Count: 9, Held: 5,
	}, sent.events()[1].GetShortBet())
}
