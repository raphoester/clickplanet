package rpc_player_names

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
)

type Player interface {
	IntroducePlayer(
		ctx context.Context,
		req *connect.Request[playerv1.IntroducePlayerRequest],
	) (*connect.Response[playerv1.IntroducePlayerResponse], error)
}

const askTimeout = time.Second

func New(player Player) *Names {
	return &Names{player: player}
}

type Names struct {
	player Player
}

// Name is the name a line keeps of an account: its username, or its guest code, drawn the first time.
func (n *Names) Name(ctx context.Context, account lines.AccountID) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	res, err := n.player.IntroducePlayer(ctx,
		connect.NewRequest(&playerv1.IntroducePlayerRequest{AccountId: account.String()}))
	if err != nil {
		return "", fmt.Errorf("failed to ask the player module the name of an account: %w", err)
	}
	return res.Msg.GetPlayer().GetName(), nil
}
