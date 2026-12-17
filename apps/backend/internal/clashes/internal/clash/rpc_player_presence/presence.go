package rpc_player_presence

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

type Player interface {
	GetLastSeen(context.Context, *connect.Request[playerv1.GetLastSeenRequest]) (*connect.Response[playerv1.GetLastSeenResponse], error)
}

func New(player Player) Presence {
	return Presence{player: player}
}

type Presence struct {
	player Player
}

func (p Presence) LastSeenAt(ctx context.Context, account clash.AccountID) (time.Time, error) {
	res, err := p.player.GetLastSeen(ctx, connect.NewRequest(&playerv1.GetLastSeenRequest{AccountId: account.String()}))
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to ask player when account %s was last seen: %w", account, err)
	}
	if at := res.Msg.GetLastSeenAt(); at != nil {
		return at.AsTime(), nil
	}
	return time.Time{}, nil
}
