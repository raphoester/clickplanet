package watch_match_handler

import (
	"context"
	"errors"
	"strings"
	"time"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flagmatches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loopmatches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/minigamemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpipscope"
)

const DefaultHeartbeat = 30 * time.Second

var ErrJSON = errors.New("a watch streams binary frames only; call WatchMatch with application/connect+proto")

type Hub interface {
	Watch(match minigame.MatchID, watcher live.Watcher, caps live.Caps) (*live.Watching, error)
}

type Matches interface {
	Watch(id minigame.MatchID, account minigame.AccountID) (live.MatchStarted, error)
}

type EventStream interface {
	Send(event *minigamesv1.MinigameEvent) error
}

type LoopMatches interface {
	Watch(id minigame.MatchID, account minigame.AccountID) (live.LoopStarted, error)
}

type FlagMatches interface {
	Watch(id minigame.MatchID, account minigame.AccountID) (live.FlagStarted, error)
}

func New(hub Hub, matches Matches, loops LoopMatches, flags FlagMatches, caps live.Caps, heartbeat time.Duration) WatchMatchHandler {
	if heartbeat <= 0 {
		heartbeat = DefaultHeartbeat
	}
	return WatchMatchHandler{hub: hub, matches: matches, loops: loops, flags: flags, caps: caps, heartbeat: heartbeat}
}

type WatchMatchHandler struct {
	hub       Hub
	matches   Matches
	loops     LoopMatches
	flags     FlagMatches
	caps      live.Caps
	heartbeat time.Duration
}

func (h WatchMatchHandler) WatchMatch(
	ctx context.Context,
	req *connect.Request[minigamesv1.WatchMatchRequest],
	stream *connect.ServerStream[minigamesv1.MinigameEvent],
) error {
	if strings.HasSuffix(req.Header().Get("Content-Type"), "json") {
		return connect.NewError(connect.CodeInvalidArgument, ErrJSON)
	}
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
	watching, err := h.hub.Watch(match, live.Watcher{Account: watcher, Scope: cpipscope.Of(cpctx.GetSourceIP(ctx))}, h.caps)
	if err != nil {
		return connect.NewError(connect.CodeResourceExhausted, err)
	}
	defer watching.Stop()
	started, err := h.started(match, watcher)
	switch {
	case errors.Is(err, planematches.ErrNoSuchMatch), errors.Is(err, loopmatches.ErrNoSuchMatch), errors.Is(err, flagmatches.ErrNoSuchMatch):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, planematches.ErrOwnMatch), errors.Is(err, loopmatches.ErrOwnMatch), errors.Is(err, flagmatches.ErrOwnMatch):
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

	var snapshot live.FlagSnapshot
	if start, ok := started.(live.FlagStarted); ok {
		snapshot = start.Snapshot()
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
		case frame, open := <-watching.Frames:
			if !open && watching.Replaced() {
				return connect.NewError(connect.CodeAborted, live.ErrReplaced)
			}
			if !open {
				return nil
			}
			if snapshot.Includes(frame.Event) {
				continue
			}
			if err := stream.Send(minigamemessage.Shared(frame)); err != nil {
				return err //nolint:wrapcheck // the stream's own error.
			}
		}
	}
}

func (h WatchMatchHandler) started(match minigame.MatchID, watcher minigame.AccountID) (live.Event, error) {
	started, err := h.matches.Watch(match, watcher)
	if !errors.Is(err, planematches.ErrNoSuchMatch) {
		return started, err //nolint:wrapcheck // mapped by the caller.
	}
	loop, err := h.loops.Watch(match, watcher)
	if !errors.Is(err, loopmatches.ErrNoSuchMatch) {
		return loop, err //nolint:wrapcheck // mapped by the caller.
	}
	return h.flags.Watch(match, watcher) //nolint:wrapcheck // mapped by the caller.
}
