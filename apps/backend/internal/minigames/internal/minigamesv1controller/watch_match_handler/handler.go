package watch_match_handler

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/minigamemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches"
)

const DefaultHeartbeat = 30 * time.Second

type Hub interface {
	Watch(match minigame.MatchID, caps live.Caps) (<-chan *live.Frame, func(), error)
}

type Matches interface {
	Watch(id minigame.MatchID, account minigame.AccountID) (live.MatchStarted, error)
}

type EventStream interface {
	Send(event *minigamesv1.MinigameEvent) error
}

func New(hub Hub, matches Matches, caps live.Caps, heartbeat time.Duration) WatchMatchHandler {
	if heartbeat <= 0 {
		heartbeat = DefaultHeartbeat
	}
	return WatchMatchHandler{hub: hub, matches: matches, caps: caps, heartbeat: heartbeat}
}

type WatchMatchHandler struct {
	hub       Hub
	matches   Matches
	caps      live.Caps
	heartbeat time.Duration
}

func (h WatchMatchHandler) WatchMatch(
	ctx context.Context,
	req *connect.Request[minigamesv1.WatchMatchRequest],
	stream *connect.ServerStream[minigamesv1.MinigameEvent],
) error {
	watcher, err := caller.WatcherOf(ctx)
	if err != nil {
		return err //nolint:wrapcheck // already the connect error the caller reads.
	}
	match, err := minigame.MatchIDOf(req.Msg.GetMatchId())
	if err != nil {
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
	return h.Watch(ctx, watcher, match, stream)
}

func (h WatchMatchHandler) Watch(ctx context.Context, watcher minigame.AccountID, match minigame.MatchID, stream EventStream) error {
	frames, stop, err := h.hub.Watch(match, h.caps)
	if err != nil {
		return connect.NewError(connect.CodeResourceExhausted, err)
	}
	defer stop()
	started, err := h.matches.Watch(match, watcher)
	switch {
	case errors.Is(err, planematches.ErrNoSuchMatch):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, planematches.ErrOwnMatch):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case err != nil:
		return err //nolint:wrapcheck // the error net answers it.
	}
	if err := stream.Send(minigamemessage.Heartbeat()); err != nil {
		return err //nolint:wrapcheck // the stream's own error.
	}
	if err := stream.Send(minigamemessage.Event(started)); err != nil {
		return err //nolint:wrapcheck // the stream's own error.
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
		case frame, open := <-frames:
			if !open {
				return nil
			}
			if err := stream.Send(minigamemessage.Shared(frame)); err != nil {
				return err //nolint:wrapcheck // the stream's own error.
			}
		}
	}
}
