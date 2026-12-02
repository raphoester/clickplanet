package buy_bonus_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/usecases/buy_bonus_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

var (
	ErrGuest       = errors.New("a guest spends no coins; sign in first")
	ErrUnknownKind = errors.New("not a kind of charge")
)

type UseCase interface {
	Execute(ctx context.Context, in buy_bonus_usecase.In) (buy_bonus_usecase.Out, error)
}

func New(useCase UseCase) BuyBonusHandler {
	return BuyBonusHandler{useCase: useCase}
}

type BuyBonusHandler struct {
	useCase UseCase
}

func (h BuyBonusHandler) BuyBonus(
	ctx context.Context, req *connect.Request[coinsv1.BuyBonusRequest],
) (*connect.Response[coinsv1.BuyBonusResponse], error) {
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
	kind, known := offers.KindOf(req.Msg.GetKind())
	if !known {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("%w: %s", ErrUnknownKind, req.Msg.GetKind()))
	}

	out, err := h.useCase.Execute(ctx, buy_bonus_usecase.In{
		Account: account, Request: request,
		Wanted: offers.Offer{Kind: kind, Quantity: req.Msg.GetQuantity(), Price: req.Msg.GetPrice()},
	})
	switch {
	case err == nil:
		return connect.NewResponse(&coinsv1.BuyBonusResponse{Balance: out.Balance}), nil
	case errors.Is(err, offers.ErrNotOnSale), errors.Is(err, offers.ErrLocked), errors.Is(err, wallets.ErrTooFew),
		errors.Is(err, purchases.ErrAnother):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}
