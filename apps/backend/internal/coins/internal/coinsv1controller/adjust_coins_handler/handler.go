package adjust_coins_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/adjust_coins_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type UseCase interface {
	Execute(ctx context.Context, in adjust_coins_usecase.In) (adjust_coins_usecase.Out, error)
}

func New(useCase UseCase) AdjustCoinsHandler {
	return AdjustCoinsHandler{useCase: useCase}
}

type AdjustCoinsHandler struct {
	useCase UseCase
}

type request interface {
	GetAccountId() string
	GetCoins() uint64
	GetReason() string
	GetDryRun() bool
}

func (h AdjustCoinsHandler) GrantCoins(
	ctx context.Context,
	req *connect.Request[coinsv1.GrantCoinsRequest],
) (*connect.Response[coinsv1.GrantCoinsResponse], error) {
	out, err := h.adjust(ctx, adjust_coins_usecase.Grant, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&coinsv1.GrantCoinsResponse{Before: out.Before, After: out.After}), nil
}

func (h AdjustCoinsHandler) TakeCoins(
	ctx context.Context,
	req *connect.Request[coinsv1.TakeCoinsRequest],
) (*connect.Response[coinsv1.TakeCoinsResponse], error) {
	out, err := h.adjust(ctx, adjust_coins_usecase.Take, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&coinsv1.TakeCoinsResponse{Before: out.Before, After: out.After}), nil
}

func (h AdjustCoinsHandler) adjust(ctx context.Context, direction adjust_coins_usecase.Direction, req request) (adjust_coins_usecase.Out, error) {
	account, err := wallets.AccountIDOf(req.GetAccountId())
	if err != nil {
		return adjust_coins_usecase.Out{}, connect.NewError(connect.CodeInvalidArgument, err)
	}
	operator := cpctx.GetOperator(ctx)
	out, err := h.useCase.Execute(ctx, adjust_coins_usecase.In{
		Account: account, Direction: direction, Coins: req.GetCoins(), Reason: req.GetReason(), DryRun: req.GetDryRun(),
		By: wallets.Operator{Account: operator.Account(), Client: operator.Client()},
	})
	switch {
	case errors.Is(err, wallets.ErrTooFew):
		return out, connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, wallets.ErrNoCoins), errors.Is(err, wallets.ErrNoReason), errors.Is(err, wallets.ErrTooMany):
		return out, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return out, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return out, nil
}
