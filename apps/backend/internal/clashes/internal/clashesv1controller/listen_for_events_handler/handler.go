package listen_for_events_handler

import (
	"context"
	"time"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
)

const DefaultHeartbeat = 30 * time.Second

type Feed interface {
	Listen() (<-chan clash.Fact, func())
}

type EventStream interface {
	Send(event *clashesv1.ClashEvent) error
}

func New(feed Feed, heartbeat time.Duration) ListenForEventsHandler {
	if heartbeat <= 0 {
		heartbeat = DefaultHeartbeat
	}
	return ListenForEventsHandler{feed: feed, heartbeat: heartbeat}
}

// A heartbeat at once, then every clash's facts. Copied from the minigames' stream: a listener too far behind is
// dropped, and its page reads the clashes again.
type ListenForEventsHandler struct {
	feed      Feed
	heartbeat time.Duration
}

func (h ListenForEventsHandler) ListenForEvents(
	ctx context.Context,
	_ *connect.Request[clashesv1.ListenForEventsRequest],
	stream *connect.ServerStream[clashesv1.ClashEvent],
) error {
	return h.Listen(ctx, stream)
}

func (h ListenForEventsHandler) Listen(ctx context.Context, stream EventStream) error {
	facts, stop := h.feed.Listen()
	defer stop()
	if err := stream.Send(clashmessage.Heartbeat()); err != nil {
		return err //nolint:wrapcheck // the stream's own error.
	}
	heartbeat := time.NewTicker(h.heartbeat)
	defer heartbeat.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-heartbeat.C:
			if err := stream.Send(clashmessage.Heartbeat()); err != nil {
				return err //nolint:wrapcheck // the stream's own error.
			}
		case fact, open := <-facts:
			if !open {
				return nil
			}
			if err := stream.Send(clashmessage.Event(fact)); err != nil {
				return err //nolint:wrapcheck // the stream's own error.
			}
		}
	}
}
