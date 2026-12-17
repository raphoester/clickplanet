package get_battle_status_handler

import (
	"context"

	"connectrpc.com/connect"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
)

type Query interface {
	BattleActive(context.Context) (bool, error)
}

func New(query Query) GetBattleStatusHandler {
	return GetBattleStatusHandler{query: query}
}

type GetBattleStatusHandler struct {
	query Query
}

func (h GetBattleStatusHandler) GetBattleStatus(ctx context.Context, _ *connect.Request[gamemasterv1.GetBattleStatusRequest]) (*connect.Response[gamemasterv1.GetBattleStatusResponse], error) {
	active, err := h.query.BattleActive(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&gamemasterv1.GetBattleStatusResponse{Active: active}), nil
}
