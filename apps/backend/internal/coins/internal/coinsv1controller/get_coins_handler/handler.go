package get_coins_handler

import (
	"context"

	"connectrpc.com/connect"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

const (
	defaultLimit = 50
	maxLimit     = 500
)

type Query interface {
	Coins(ctx context.Context, account wallets.AccountID, limit int) (*coinsv1.GetCoinsResponse, error)
}

func New(query Query) GetCoinsHandler {
	return GetCoinsHandler{query: query}
}

type GetCoinsHandler struct {
	query Query
}

func (h GetCoinsHandler) GetCoins(
	ctx context.Context,
	req *connect.Request[coinsv1.GetCoinsRequest],
) (*connect.Response[coinsv1.GetCoinsResponse], error) {
	account, err := wallets.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	limit := min(int(req.Msg.GetLimit()), maxLimit)
	if limit == 0 {
		limit = defaultLimit
	}
	coins, err := h.query.Coins(ctx, account, limit)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(coins), nil
}
