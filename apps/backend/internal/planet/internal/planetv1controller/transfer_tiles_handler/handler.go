package transfer_tiles_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/transfer_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lockmessage"
)

type UseCase interface {
	Execute(ctx context.Context, in transfer_tiles_usecase.In) (int, error)
}

func New(useCase UseCase) TransferTilesHandler {
	return TransferTilesHandler{useCase: useCase}
}

type TransferTilesHandler struct {
	useCase UseCase
}

func (h TransferTilesHandler) TransferTiles(
	ctx context.Context,
	req *connect.Request[planetv1.TransferTilesRequest],
) (*connect.Response[planetv1.TransferTilesResponse], error) {
	id, err := locks.TransferIDOf(req.Msg.GetTransferId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	ids := make([]locks.ID, len(req.Msg.GetLockIds()))
	for i, value := range req.Msg.GetLockIds() {
		if ids[i], err = locks.IDOf(value); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
	}
	items := make([]clicks.Handover, len(req.Msg.GetItems()))
	for i, item := range req.Msg.GetItems() {
		to, err := locks.AccountIDOf(item.GetToAccountId())
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		items[i] = clicks.Handover{Tile: item.GetTileId(), To: to, Country: item.GetToCountryId()}
	}
	moved, err := h.useCase.Execute(ctx, transfer_tiles_usecase.In{
		Transfer: id, Locks: ids, Board: clicks.BoardName(req.Msg.GetBoard()), Items: items,
	})
	if err != nil {
		return nil, lockmessage.ToConnect(err, connect.CodeUnavailable) //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.TransferTilesResponse{Moved: uint32(moved)}), nil //nolint:gosec // at most the locked tiles.
}
