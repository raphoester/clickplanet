package buy_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/usecases/buy_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

var ErrGuest = errors.New("a guest spends no coins; sign in first")

type UseCase interface {
	Execute(ctx context.Context, in buy_usecase.In) (buy_usecase.Out, error)
}

func New(useCase UseCase) BuyHandler {
	return BuyHandler{useCase: useCase}
}

type BuyHandler struct {
	useCase UseCase
}

func (h BuyHandler) Buy(
	ctx context.Context, req *connect.Request[coinsv1.BuyRequest],
) (*connect.Response[coinsv1.BuyResponse], error) {
	account, err := caller.AccountOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	if !cpctx.GetLinked(ctx) {
		return nil, connect.NewError(connect.CodePermissionDenied, ErrGuest)
	}
	request, err := purchases.RequestIDOf(req.Msg.GetRequestId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	wanted, err := offers.OfferOf(req.Msg.GetOffer(), "offer")
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	out, err := h.useCase.Execute(ctx, buy_usecase.In{Account: account, Request: request, Wanted: wanted})
	switch {
	case err == nil:
		return connect.NewResponse(&coinsv1.BuyResponse{Balance: out.Balance}), nil
	case errors.Is(err, offers.ErrNotOnSale), errors.Is(err, offers.ErrLocked), errors.Is(err, wallets.ErrTooFew),
		errors.Is(err, purchases.ErrAnother), errors.Is(err, purchases.ErrNotNextLevel):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}
