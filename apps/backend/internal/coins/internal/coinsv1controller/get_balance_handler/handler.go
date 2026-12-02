package get_balance_handler

import (
	"context"

	"connectrpc.com/connect"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

type Query interface {
	Balance(ctx context.Context, account wallets.AccountID) (*coinsv1.GetBalanceResponse, error)
}

func New(query Query) GetBalanceHandler {
	return GetBalanceHandler{query: query}
}

type GetBalanceHandler struct {
	query Query
}

func (h GetBalanceHandler) GetBalance(
	ctx context.Context,
	_ *connect.Request[coinsv1.GetBalanceRequest],
) (*connect.Response[coinsv1.GetBalanceResponse], error) {
	account, err := caller.AccountOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	balance, err := h.query.Balance(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(balance), nil
}
