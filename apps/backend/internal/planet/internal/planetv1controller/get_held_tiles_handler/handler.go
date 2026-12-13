package get_held_tiles_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lockmessage"
)

type Tiles interface {
	HeldNearest(account locks.AccountID, near uint32) ([]uint32, clicks.BoardID, error)
}

func New(tiles Tiles, grounds lockmessage.Grounds) GetHeldTilesHandler {
	return GetHeldTilesHandler{tiles: tiles, grounds: grounds}
}

type GetHeldTilesHandler struct {
	tiles   Tiles
	grounds lockmessage.Grounds
}

func (h GetHeldTilesHandler) GetHeldTiles(
	ctx context.Context,
	req *connect.Request[planetv1.GetHeldTilesRequest],
) (*connect.Response[planetv1.GetHeldTilesResponse], error) {
	account, err := locks.AccountIDOf(clicks.PayerOf(ctx).Account)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	tiles, at, err := h.tiles.HeldNearest(account, req.Msg.GetNearTileId())
	if err != nil {
		return nil, lockmessage.ToConnect(err, connect.CodeFailedPrecondition) //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	board, err := lockmessage.BoardName(h.grounds, at)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.GetHeldTilesResponse{Board: board, TileIds: tiles}), nil
}
