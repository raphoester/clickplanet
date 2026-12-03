package buy_flag_time_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/usecases/buy_flag_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

var (
	ErrGuest         = errors.New("a guest spends no coins; sign in first")
	ErrUnknownPeriod = errors.New("not a period of flag time")
)

type UseCase interface {
	Execute(ctx context.Context, in buy_flag_time_usecase.In) (buy_flag_time_usecase.Out, error)
}

func New(useCase UseCase) BuyFlagTimeHandler {
	return BuyFlagTimeHandler{useCase: useCase}
}

type BuyFlagTimeHandler struct {
	useCase UseCase
}

func (h BuyFlagTimeHandler) BuyFlagTime(
	ctx context.Context, req *connect.Request[coinsv1.BuyFlagTimeRequest],
) (*connect.Response[coinsv1.BuyFlagTimeResponse], error) {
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
	period, known := flagtime.PeriodOf(req.Msg.GetPeriod())
	if !known {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("%w: %s", ErrUnknownPeriod, req.Msg.GetPeriod()))
	}
	out, err := h.useCase.Execute(ctx, buy_flag_time_usecase.In{
		Account: account, Request: request, Wanted: flagtime.Offer{Period: period, Price: req.Msg.GetPrice()},
	})
	switch {
	case err == nil:
		return connect.NewResponse(&coinsv1.BuyFlagTimeResponse{Balance: out.Balance}), nil
	case errors.Is(err, flagtime.ErrNotOnSale), errors.Is(err, flagtime.ErrTooNew), errors.Is(err, wallets.ErrTooFew),
		errors.Is(err, flagtime.ErrAnother):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}
