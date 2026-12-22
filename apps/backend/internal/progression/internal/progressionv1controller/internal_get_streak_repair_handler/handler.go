package internal_get_streak_repair_handler

import (
	"context"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

type Query interface {
	StreakRepair(context.Context, accounts.AccountID) (*progressionv1.InternalGetStreakRepairResponse, error)
}

type GetStreakRepairHandler struct {
	query Query
}

func New(query Query) GetStreakRepairHandler {
	return GetStreakRepairHandler{query: query}
}

func (h GetStreakRepairHandler) GetStreakRepair(
	ctx context.Context, req *connect.Request[progressionv1.InternalGetStreakRepairRequest],
) (*connect.Response[progressionv1.InternalGetStreakRepairResponse], error) {
	account, err := accounts.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	answer, err := h.query.StreakRepair(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(answer), nil
}
