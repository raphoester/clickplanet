package get_my_checkout_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_checkout_handler/checkout_query"
)

type Query interface {
	Mine(ctx context.Context, buyer orders.AccountID, id orders.CheckoutID) (*shopv1.GetMyCheckoutResponse, error)
}

func New(query Query) GetMyCheckoutHandler {
	return GetMyCheckoutHandler{query: query}
}

type GetMyCheckoutHandler struct {
	query Query
}

func (h GetMyCheckoutHandler) GetMyCheckout(
	ctx context.Context, req *connect.Request[shopv1.GetMyCheckoutRequest],
) (*connect.Response[shopv1.GetMyCheckoutResponse], error) {
	buyer, err := orders.BuyerOf(cpctx.GetAccount(ctx), cpctx.GetLinked(ctx))
	id := orders.ParseCheckoutID(req.Msg.GetCheckoutId())
	if err != nil || id == "" {
		return nil, connect.NewError(connect.CodeNotFound, checkout_query.ErrUnknown)
	}
	checkout, err := h.query.Mine(ctx, buyer, id)
	if errors.Is(err, checkout_query.ErrUnknown) {
		return nil, connect.NewError(connect.CodeNotFound, checkout_query.ErrUnknown)
	}
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	response := connect.NewResponse(checkout)
	response.Header().Set("Cache-Control", "private, no-store")
	return response, nil
}
