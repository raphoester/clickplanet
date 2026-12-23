package rpc_player_roster_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances/rpc_player_roster"
)

type receiver struct {
	called chan map[string]string
	resume chan error
}

func (p receiver) SetPresenceFlags(ctx context.Context, req *connect.Request[playerv1.SetPresenceFlagsRequest]) (*connect.Response[playerv1.SetPresenceFlagsResponse], error) {
	select {
	case p.called <- req.Msg.GetFlags():
	case <-ctx.Done():
		return nil, fmt.Errorf("send flags: %w", ctx.Err())
	}
	select {
	case err := <-p.resume:
		return connect.NewResponse(&playerv1.SetPresenceFlagsResponse{}), err
	case <-ctx.Done():
		return nil, fmt.Errorf("receive flags: %w", ctx.Err())
	}
}

func TestRosterRestoresAtBootAndCoalescesChangesEvenIfTheFirstRequestFails(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	p := receiver{called: make(chan map[string]string), resume: make(chan error, 1)}
	var left atomic.Bool
	r := rpc_player_roster.New(p, func() map[string]string {
		if left.Load() {
			return nil
		}
		return map[string]string{"a": "event"}
	}, slog.New(slog.DiscardHandler))
	done := make(chan struct{})
	go func() { defer close(done); r.Run(ctx) }()
	next := func() map[string]string {
		t.Helper()
		select {
		case got := <-p.called:
			return got
		case <-ctx.Done():
			t.Fatal("no roster update")
			return nil
		}
	}
	require.Equal(t, map[string]string{"a": "event"}, next())
	left.Store(true)
	for range 100 {
		r.Changed()
	}
	p.resume <- errors.New("offline")
	require.Empty(t, next())
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("runner did not stop")
	}
}
