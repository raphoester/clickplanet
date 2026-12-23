package rpc_player_roster

import (
	"context"
	"log/slog"
	"time"

	"connectrpc.com/connect"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
)

type Player interface {
	SetPresenceFlags(ctx context.Context, req *connect.Request[playerv1.SetPresenceFlagsRequest]) (*connect.Response[playerv1.SetPresenceFlagsResponse], error)
}

// Roster sends a complete replacement after a restart or a change. Coalescing
// also turns the simultaneous return of all supporters into one small call.
type Roster struct {
	player   Player
	snapshot func() map[string]string
	logger   *slog.Logger
	wake     chan struct{}
}

func New(player Player, snapshot func() map[string]string, logger *slog.Logger) *Roster {
	return &Roster{player: player, snapshot: snapshot, logger: logger, wake: make(chan struct{}, 1)}
}

func (r *Roster) Name() string { return "planet-presence-flags" }

// Changed runs under the map lock. Only the runner ever reads or sends.
func (r *Roster) Changed() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

func (r *Roster) Run(ctx context.Context) {
	r.Changed()
	var retry <-chan time.Time
	delay := time.Second
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.wake:
		case <-retry:
		}
		flags := r.snapshot()
		call, cancel := context.WithTimeout(ctx, 2*time.Second)
		_, err := r.player.SetPresenceFlags(call, connect.NewRequest(&playerv1.SetPresenceFlagsRequest{Flags: flags}))
		cancel()
		retry = nil
		if err == nil {
			delay = time.Second
		} else if ctx.Err() == nil {
			r.logger.Warn("failed to refresh presence flags", slog.Any("error", err))
			retry = time.After(delay)
			delay = min(30*time.Second, delay*2)
		}
	}
}
