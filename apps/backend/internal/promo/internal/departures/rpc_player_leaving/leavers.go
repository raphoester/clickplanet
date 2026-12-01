// Package rpc_player_leaving asks player which accounts are leaving, in player's words: it knows the accounts asked
// deleted before promo heard its streams.
package rpc_player_leaving

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures"
)

type Player interface {
	GetLeaving(context.Context, *connect.Request[playerv1.GetLeavingRequest]) (*connect.Response[playerv1.GetLeavingResponse], error)
}

func New(player Player) Leavers {
	return Leavers{player: player}
}

type Leavers struct {
	player Player
}

var _ departures.Leavers = Leavers{}

func (l Leavers) Leaving(ctx context.Context, accounts []departures.AccountID) ([]departures.AccountID, error) {
	ids := make([]string, 0, len(accounts))
	for _, account := range accounts {
		ids = append(ids, account.String())
	}
	answer, err := l.player.GetLeaving(ctx, connect.NewRequest(&playerv1.GetLeavingRequest{AccountIds: ids}))
	if err != nil {
		return nil, fmt.Errorf("failed to ask player which accounts are leaving: %w", err)
	}
	leaving := make([]departures.AccountID, 0, len(answer.Msg.GetAccountIds()))
	for _, id := range answer.Msg.GetAccountIds() {
		account, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("player answered %q as an account leaving: %w", id, err)
		}
		leaving = append(leaving, departures.AccountID(account))
	}
	return leaving, nil
}
