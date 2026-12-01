package keep_tiles_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/keep_tiles_usecase"
)

type UseCase interface {
	Execute(ctx context.Context, in keep_tiles_usecase.In) error
}

func New(useCase UseCase) KeepTilesHandler {
	return KeepTilesHandler{useCase: useCase}
}

type KeepTilesHandler struct {
	useCase UseCase
}

func (h KeepTilesHandler) KeepTiles(
	ctx context.Context,
	req *connect.Request[planetv1.KeepTilesRequest],
) (*connect.Response[planetv1.KeepTilesResponse], error) {
	payer := clicks.PayerOf(ctx)
	account, err := moves.AccountIDOf(payer.Account)
	if !payer.Linked || err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, moves.ErrNoAccount)
	}
	err = h.useCase.Execute(ctx, keep_tiles_usecase.In{Account: account, Flag: req.Msg.GetCountryId()})
	switch {
	case err == nil:
		return connect.NewResponse(&planetv1.KeepTilesResponse{}), nil
	case errors.Is(err, moves.ErrNoOffer), errors.Is(err, moves.ErrAnswered):
		return nil, connect.NewError(connect.CodeFailedPrecondition, moves.ErrNoOffer)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}
