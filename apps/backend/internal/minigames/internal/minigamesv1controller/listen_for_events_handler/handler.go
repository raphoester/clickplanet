package listen_for_events_handler

import (
	"context"
	"time"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/minigamemessage"
)

const DefaultHeartbeat = 30 * time.Second

type Hub interface {
	Listen(account minigame.AccountID) (<-chan live.Event, func())
}

type Practice interface {
	State(account minigame.AccountID) live.Practice
}

type Matches interface {
	Current(account minigame.AccountID) (live.MatchStarted, bool)
}

type EventStream interface {
	Send(event *minigamesv1.MinigameEvent) error
}

func New(hub Hub, practice Practice, matches Matches, heartbeat time.Duration) ListenForEventsHandler {
	if heartbeat <= 0 {
		heartbeat = DefaultHeartbeat
	}
	return ListenForEventsHandler{hub: hub, practice: practice, matches: matches, heartbeat: heartbeat}
}

type ListenForEventsHandler struct {
	hub       Hub
	practice  Practice
	matches   Matches
	heartbeat time.Duration
}

func (h ListenForEventsHandler) ListenForEvents(
	ctx context.Context,
	_ *connect.Request[minigamesv1.ListenForEventsRequest],
	stream *connect.ServerStream[minigamesv1.MinigameEvent],
) error {
	pilot, err := caller.PilotOf(ctx)
	if err != nil {
		return err //nolint:wrapcheck // already the connect error the caller reads.
	}
	return h.Listen(ctx, pilot, stream)
}

func (h ListenForEventsHandler) Listen(ctx context.Context, pilot minigame.AccountID, stream EventStream) error {
	events, stop := h.hub.Listen(pilot)
	defer stop()
	if err := stream.Send(minigamemessage.Heartbeat()); err != nil {
		return err //nolint:wrapcheck // the stream's own error.
	}
	if err := stream.Send(minigamemessage.Event(h.practice.State(pilot))); err != nil {
		return err //nolint:wrapcheck // the stream's own error.
	}
	if started, ok := h.matches.Current(pilot); ok {
		if err := stream.Send(minigamemessage.Event(started)); err != nil {
			return err //nolint:wrapcheck // the stream's own error.
		}
	}

	heartbeat := time.NewTicker(h.heartbeat)
	defer heartbeat.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-heartbeat.C:
			if err := stream.Send(minigamemessage.Heartbeat()); err != nil {
				return err //nolint:wrapcheck // the stream's own error.
			}
		case event, open := <-events:
			if !open {
				return nil
			}
			if err := stream.Send(minigamemessage.Event(event)); err != nil {
				return err //nolint:wrapcheck // the stream's own error.
			}
		}
	}
}
