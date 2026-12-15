package internal_get_level_handler

import (
	"context"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

type Query interface {
	LevelKept(ctx context.Context, account accounts.AccountID) (uint32, error)
}

func New(query Query) GetLevelHandler {
	return GetLevelHandler{query: query}
}

type GetLevelHandler struct {
	query Query
}

func (h GetLevelHandler) GetLevel(
	ctx context.Context, req *connect.Request[progressionv1.InternalGetLevelRequest],
) (*connect.Response[progressionv1.InternalGetLevelResponse], error) {
	account, err := accounts.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	level, err := h.query.LevelKept(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}

	return connect.NewResponse(&progressionv1.InternalGetLevelResponse{Level: level}), nil
}
