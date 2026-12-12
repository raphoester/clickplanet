package use_credit_handler

import (
	"context"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/checkoutmessage"
)

type UseCase interface {
	UseCredit(ctx context.Context, in create_checkout_usecase.Credit) error
}

func New(useCase UseCase) UseCreditHandler {
	return UseCreditHandler{useCase: useCase}
}

type UseCreditHandler struct {
	useCase UseCase
}

func (h UseCreditHandler) UseCredit(
	ctx context.Context,
	req *connect.Request[shopv1.UseCreditRequest],
) (*connect.Response[shopv1.UseCreditResponse], error) {
	target, err := orders.ParseTarget(req.Msg.GetSubmissionId(), req.Msg.GetFlag())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	err = h.useCase.UseCredit(ctx, create_checkout_usecase.Credit{
		Account: cpctx.GetAccount(ctx), Linked: cpctx.GetLinked(ctx), ID: req.Msg.GetCreditId(), Target: target,
	})
	if err != nil {
		return nil, checkoutmessage.Refusal(err) //nolint:wrapcheck // maps the refusal.
	}
	return connect.NewResponse(&shopv1.UseCreditResponse{}), nil
}
