package lock_tiles_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/lock_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lockmessage"
)

type UseCase interface {
	Execute(ctx context.Context, in lock_tiles_usecase.In) error
}

func New(useCase UseCase) LockTilesHandler {
	return LockTilesHandler{useCase: useCase}
}

type LockTilesHandler struct {
	useCase UseCase
}

func (h LockTilesHandler) LockTiles(
	ctx context.Context,
	req *connect.Request[planetv1.LockTilesRequest],
) (*connect.Response[planetv1.LockTilesResponse], error) {
	id, err := locks.IDOf(req.Msg.GetLockId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	holder, err := locks.AccountIDOf(req.Msg.GetHolderAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := h.useCase.Execute(ctx, lock_tiles_usecase.In{
		Country: req.Msg.GetCountryId(), Lock: id, Holder: holder, Board: clicks.BoardName(req.Msg.GetBoard()), Tiles: req.Msg.GetTileIds(),
	}); err != nil {
		return nil, lockmessage.ToConnect(err, connect.CodeFailedPrecondition) //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.LockTilesResponse{}), nil
}
