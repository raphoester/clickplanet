package listen_for_events_handler

import (
	"context"
	"time"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lobbymessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

const DefaultHeartbeat = 30 * time.Second

type Feed interface {
	Listen() (<-chan lobby.Fact, func())
}

type EventStream interface {
	Send(event *lobbiesv1.LobbyEvent) error
}

func New(feed Feed, heartbeat time.Duration) ListenForEventsHandler {
	if heartbeat <= 0 {
		heartbeat = DefaultHeartbeat
	}
	return ListenForEventsHandler{feed: feed, heartbeat: heartbeat}
}

// A heartbeat at once, then every lobby's facts. Copied from the minigames' stream: a listener too far behind is
// dropped, and its page reads the lobbies again.
type ListenForEventsHandler struct {
	feed      Feed
	heartbeat time.Duration
}

func (h ListenForEventsHandler) ListenForEvents(
	ctx context.Context,
	_ *connect.Request[lobbiesv1.ListenForEventsRequest],
	stream *connect.ServerStream[lobbiesv1.LobbyEvent],
) error {
	return h.Listen(ctx, stream)
}

func (h ListenForEventsHandler) Listen(ctx context.Context, stream EventStream) error {
	facts, stop := h.feed.Listen()
	defer stop()
	if err := stream.Send(lobbymessage.Heartbeat()); err != nil {
		return err //nolint:wrapcheck // the stream's own error.
	}
	heartbeat := time.NewTicker(h.heartbeat)
	defer heartbeat.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-heartbeat.C:
			if err := stream.Send(lobbymessage.Heartbeat()); err != nil {
				return err //nolint:wrapcheck // the stream's own error.
			}
		case fact, open := <-facts:
			if !open {
				return nil
			}
			if err := stream.Send(lobbymessage.Event(fact)); err != nil {
				return err //nolint:wrapcheck // the stream's own error.
			}
		}
	}
}
