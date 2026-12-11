package revert_player_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/ask_revert_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type UseCase interface {
	Execute(ctx context.Context, in ask_revert_usecase.In) (reverts.Revert, error)
}

func New(useCase UseCase) RevertPlayerHandler {
	return RevertPlayerHandler{useCase: useCase}
}

type RevertPlayerHandler struct {
	useCase UseCase
}

func (h RevertPlayerHandler) RevertPlayer(
	ctx context.Context,
	req *connect.Request[planetv1.RevertPlayerRequest],
) (*connect.Response[planetv1.RevertPlayerResponse], error) {
	operator := cpctx.GetOperator(ctx)
	revert, err := h.useCase.Execute(ctx, ask_revert_usecase.In{
		Scope:   req.Msg.GetScope(),
		Account: req.Msg.GetAccountId(),
		DryRun:  req.Msg.GetDryRun(),
		By:      reverts.OperatorOf(operator.Account(), operator.Client()),
	})

	switch {
	case err == nil:
		return connect.NewResponse(&planetv1.RevertPlayerResponse{RevertId: revert.TakeSnapshot().ID.String()}), nil
	case errors.Is(err, ledger.ErrInvalidScope), errors.Is(err, ledger.ErrInvalidAccount), errors.Is(err, ledger.ErrNoCaller):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return nil, err
	}
}
