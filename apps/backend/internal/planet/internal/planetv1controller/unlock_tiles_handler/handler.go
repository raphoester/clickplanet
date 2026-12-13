package unlock_tiles_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lockmessage"
)

type UseCase interface {
	Execute(ctx context.Context, id locks.ID) error
}

func New(useCase UseCase) UnlockTilesHandler {
	return UnlockTilesHandler{useCase: useCase}
}

type UnlockTilesHandler struct {
	useCase UseCase
}

func (h UnlockTilesHandler) UnlockTiles(
	ctx context.Context,
	req *connect.Request[planetv1.UnlockTilesRequest],
) (*connect.Response[planetv1.UnlockTilesResponse], error) {
	id, err := locks.IDOf(req.Msg.GetLockId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := h.useCase.Execute(ctx, id); err != nil {
		return nil, lockmessage.ToConnect(err, connect.CodeUnavailable) //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.UnlockTilesResponse{}), nil
}
