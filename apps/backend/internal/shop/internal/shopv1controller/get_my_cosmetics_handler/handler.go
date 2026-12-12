package get_my_cosmetics_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/cosmeticmessage"
)

type Query interface {
	Mine(context.Context, orders.AccountID) (*shopv1.GetMyCosmeticsResponse, error)
}

type GetMyCosmeticsHandler struct{ Query Query }

func (h GetMyCosmeticsHandler) GetMyCosmetics(
	ctx context.Context,
	_ *connect.Request[shopv1.GetMyCosmeticsRequest],
) (*connect.Response[shopv1.GetMyCosmeticsResponse], error) {
	buyer, err := cosmeticmessage.Buyer(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodePermissionDenied, orders.ErrGuest)
	}
	mine, err := h.Query.Mine(ctx, buyer)
	if err != nil {
		return nil, fmt.Errorf("read collection: %w", err)
	}
	return connect.NewResponse(mine), nil
}
