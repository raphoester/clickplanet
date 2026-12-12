package create_cosmetic_checkout_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/cosmeticmessage"
)

type Sales interface {
	Create(context.Context, cosmetics.Checkout) (cosmetics.Page, error)
}

type CreateCosmeticCheckoutHandler struct{ Sales Sales }

func (h CreateCosmeticCheckoutHandler) CreateCosmeticCheckout(
	ctx context.Context,
	req *connect.Request[shopv1.CreateCosmeticCheckoutRequest],
) (*connect.Response[shopv1.CreateCosmeticCheckoutResponse], error) {
	buyer, err := cosmeticmessage.Buyer(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodePermissionDenied, orders.ErrGuest)
	}
	source, err := orders.ParseSource(req.Msg.GetSource())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, orders.ErrInvalidSource)
	}
	page, err := h.Sales.Create(ctx, cosmetics.Checkout{
		Buyer: buyer, Product: cosmetics.ProductID(req.Msg.GetProductId()), StartsNow: req.Msg.GetStartsNow(), Source: source,
		LiveMode: req.Msg.GetLiveMode(), Amount: req.Msg.GetAmount(), Currency: req.Msg.GetCurrency(),
	})
	switch {
	case errors.Is(err, cosmetics.ErrOwned):
		return nil, connect.NewError(connect.CodeAlreadyExists, cosmetics.ErrOwned)
	case errors.Is(err, cosmetics.ErrReserved):
		return nil, connect.NewError(connect.CodeFailedPrecondition, cosmetics.ErrReserved)
	case errors.Is(err, cosmetics.ErrUnavailable):
		return nil, connect.NewError(connect.CodeFailedPrecondition, cosmetics.ErrUnavailable)
	case errors.Is(err, cosmetics.ErrConsent):
		return nil, connect.NewError(connect.CodeInvalidArgument, cosmetics.ErrConsent)
	case err != nil:
		return nil, err
	}
	return connect.NewResponse(&shopv1.CreateCosmeticCheckoutResponse{OrderId: string(page.Order), Url: page.URL}), nil
}
