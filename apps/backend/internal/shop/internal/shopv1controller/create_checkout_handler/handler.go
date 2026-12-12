package create_checkout_handler

import (
	"context"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/checkoutmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/renewalmessage"
)

type UseCase interface {
	Execute(ctx context.Context, in create_checkout_usecase.In) (create_checkout_usecase.Result, error)
}

func New(useCase UseCase) CreateCheckoutHandler {
	return CreateCheckoutHandler{useCase: useCase}
}

type CreateCheckoutHandler struct {
	useCase UseCase
}

func (h CreateCheckoutHandler) CreateCheckout(
	ctx context.Context,
	req *connect.Request[shopv1.CreateCheckoutRequest],
) (*connect.Response[shopv1.CreateCheckoutResponse], error) {
	target, err := orders.ParseTarget(req.Msg.GetSubmissionId(), req.Msg.GetFlag())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	page, err := h.useCase.Execute(ctx, create_checkout_usecase.In{
		Account: cpctx.GetAccount(ctx), Linked: cpctx.GetLinked(ctx), Plan: renewalmessage.PlanOf(req.Msg.GetPlan()),
		Target: target, StartsNow: req.Msg.GetStartsNow(), Source: req.Msg.GetSource(), Previous: req.Msg.GetPreviousCheckoutId(),
	})
	if err != nil {
		return nil, checkoutmessage.Refusal(err) //nolint:wrapcheck // maps the refusal.
	}
	return connect.NewResponse(&shopv1.CreateCheckoutResponse{Url: page.URL, CheckoutId: string(page.ID)}), nil
}
