package listen_for_events_handler_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/inprocess_clash_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/listen_for_events_handler"
)

type stream struct {
	mu   sync.Mutex
	sent []*clashesv1.ClashEvent
}

func (s *stream) Send(event *clashesv1.ClashEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent = append(s.sent, event)
	return nil
}

func (s *stream) events() []*clashesv1.ClashEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*clashesv1.ClashEvent(nil), s.sent...)
}

func TestTheStreamOpensWithAHeartbeatThenTellsEachFact(t *testing.T) {
	feed := inprocess_clash_feed.New()
	sent := &stream{}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error)
	go func() { done <- listen_for_events_handler.New(feed, time.Hour).Listen(ctx, sent) }()
	require.Eventually(t, func() bool { return len(sent.events()) == 1 }, time.Second, 5*time.Millisecond)
	id := clash.NewID()

	feed.Tell(clash.BetShort{
		Clash: id, Version: 4, Account: clash.AccountID{15: 1}, Count: 9, Held: 5,
		Stake: []clash.TileID{3, 4, 5, 6, 7},
	})

	require.Eventually(t, func() bool { return len(sent.events()) == 2 }, time.Second, 5*time.Millisecond)
	cancel()
	require.NoError(t, <-done)
	assert.NotNil(t, sent.events()[0].GetHeartbeat())
	assert.Equal(t, &clashesv1.BetShort{
		ClashId: id.String(), Version: 4, AccountId: "00000000-0000-0000-0000-000000000001", Count: 9, Held: 5,
		StakeTileIds: []uint32{3, 4, 5, 6, 7},
	}, sent.events()[1].GetShortBet())
}
