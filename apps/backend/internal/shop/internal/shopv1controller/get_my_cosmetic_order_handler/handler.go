package get_my_cosmetic_order_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/cosmeticmessage"
)

type Query interface {
	Mine(context.Context, orders.AccountID, cosmetics.OrderID) (*shopv1.CosmeticOrder, error)
}

type GetMyCosmeticOrderHandler struct{ Query Query }

func (h GetMyCosmeticOrderHandler) GetMyCosmeticOrder(
	ctx context.Context,
	req *connect.Request[shopv1.GetMyCosmeticOrderRequest],
) (*connect.Response[shopv1.GetMyCosmeticOrderResponse], error) {
	buyer, err := cosmeticmessage.Buyer(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodePermissionDenied, orders.ErrGuest)
	}
	id, err := uuid.Parse(req.Msg.GetOrderId())
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, cosmetics.ErrUnknown)
	}
	order, err := h.Query.Mine(ctx, buyer, cosmetics.OrderID(id.String()))
	if errors.Is(err, cosmetics.ErrUnknown) {
		return nil, connect.NewError(connect.CodeNotFound, cosmetics.ErrUnknown)
	}
	if err != nil {
		return nil, fmt.Errorf("read order: %w", err)
	}
	return connect.NewResponse(&shopv1.GetMyCosmeticOrderResponse{Order: order}), nil
}
