package get_worn_cosmetics_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

type Query interface {
	Worn(context.Context, []orders.AccountID) (*shopv1.GetWornCosmeticsResponse, error)
}

type GetWornCosmeticsHandler struct{ Query Query }

func (h GetWornCosmeticsHandler) GetWornCosmetics(
	ctx context.Context,
	req *connect.Request[shopv1.GetWornCosmeticsRequest],
) (*connect.Response[shopv1.GetWornCosmeticsResponse], error) {
	ids := req.Msg.GetAccountIds()
	if len(ids) > 100 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("at most 100 accounts"))
	}
	accounts := make([]orders.AccountID, 0, len(ids))
	for _, id := range ids {
		account, err := orders.ParseAccountID(id)
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, orders.ErrInvalidAccount)
		}
		accounts = append(accounts, account)
	}
	worn, err := h.Query.Worn(ctx, accounts)
	if err != nil {
		return nil, fmt.Errorf("read public appearance: %w", err)
	}
	return connect.NewResponse(worn), nil
}
