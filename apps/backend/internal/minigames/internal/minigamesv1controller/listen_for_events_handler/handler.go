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

type LoopMatches interface {
	Current(account minigame.AccountID) (live.LoopStarted, bool)
}

type FlagMatches interface {
	Current(account minigame.AccountID) (live.FlagStarted, bool)
}

type EventStream interface {
	Send(event *minigamesv1.MinigameEvent) error
}

type Rooms struct {
	Planes Practice
	Loops  Practice
	Flags  Practice
}

func New(hub Hub, rooms Rooms, matches Matches, loops LoopMatches, flags FlagMatches, heartbeat time.Duration) ListenForEventsHandler {
	if heartbeat <= 0 {
		heartbeat = DefaultHeartbeat
	}
	return ListenForEventsHandler{hub: hub, rooms: rooms, matches: matches, loops: loops, flags: flags, heartbeat: heartbeat}
}

type ListenForEventsHandler struct {
	hub       Hub
	rooms     Rooms
	matches   Matches
	loops     LoopMatches
	flags     FlagMatches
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
	var snapshot live.FlagSnapshot
	for _, event := range h.now(pilot) {
		if start, ok := event.(live.FlagStarted); ok {
			snapshot = start.Snapshot()
		}
		if err := stream.Send(minigamemessage.Event(event)); err != nil {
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
			if snapshot.Includes(event) {
				continue
			}
			if err := stream.Send(minigamemessage.Event(event)); err != nil {
				return err //nolint:wrapcheck // the stream's own error.
			}
		}
	}
}

func (h ListenForEventsHandler) now(pilot minigame.AccountID) []live.Event {
	events := []live.Event{h.rooms.Planes.State(pilot), h.rooms.Loops.State(pilot), h.rooms.Flags.State(pilot)}
	if started, ok := h.matches.Current(pilot); ok {
		events = append(events, started)
	}
	if started, ok := h.loops.Current(pilot); ok {
		events = append(events, started)
	}
	if started, ok := h.flags.Current(pilot); ok {
		events = append(events, started)
	}
	return events
}
