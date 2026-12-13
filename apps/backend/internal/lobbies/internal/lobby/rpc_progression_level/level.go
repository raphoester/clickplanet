package rpc_progression_level

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

type Progression interface {
	GetLevel(
		ctx context.Context, req *connect.Request[progressionv1.InternalGetLevelRequest],
	) (*connect.Response[progressionv1.InternalGetLevelResponse], error)
}

func New(progression Progression) Levels {
	return Levels{progression: progression}
}

type Levels struct {
	progression Progression
}

func (l Levels) LevelOf(ctx context.Context, account lobby.AccountID) (uint32, error) {
	res, err := l.progression.GetLevel(ctx, connect.NewRequest(&progressionv1.InternalGetLevelRequest{
		AccountId: account.String(),
	}))
	if err != nil {
		return 0, fmt.Errorf("failed to ask progression for account %s's level: %w", account, err)
	}
	return res.Msg.GetLevel(), nil
}
