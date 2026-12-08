package grant_freezes_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase"
)

func New(useCase grant_freezes_usecase.Executor) GrantFreezesHandler {
	return GrantFreezesHandler{useCase: useCase}
}

type GrantFreezesHandler struct {
	useCase grant_freezes_usecase.Executor
}

func (h GrantFreezesHandler) GrantFreezes(
	ctx context.Context,
	req *connect.Request[progressionv1.GrantFreezesRequest],
) (*connect.Response[progressionv1.GrantFreezesResponse], error) {
	account, err := accounts.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	id, err := stats.FreezeGrantIDOf(stats.FromOperator, req.Msg.GetGrantId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	granted, err := h.useCase.Execute(ctx, grant_freezes_usecase.In{
		Account: account, Grant: stats.FreezeGrant{ID: id, Freezes: req.Msg.GetFreezes()}, DryRun: req.Msg.GetDryRun(),
	})
	switch {
	case errors.Is(err, stats.ErrNoStats):
		return nil, connect.NewError(connect.CodeNotFound, stats.ErrNoStats)
	case errors.Is(err, stats.ErrNoFreezes):
		return nil, connect.NewError(connect.CodeInvalidArgument, stats.ErrNoFreezes)
	case errors.Is(err, stats.ErrGrantedAlready):
		return nil, connect.NewError(connect.CodeAlreadyExists, stats.ErrGrantedAlready)
	case errors.Is(err, stats.ErrFreezesFull):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}

	return connect.NewResponse(&progressionv1.GrantFreezesResponse{
		HeldBefore: granted.Before.FreezesHeld(), HeldAfter: granted.After.FreezesHeld(),
	}), nil
}
