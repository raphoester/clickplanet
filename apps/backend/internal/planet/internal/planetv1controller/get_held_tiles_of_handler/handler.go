package get_held_tiles_of_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lockmessage"
)

type Tiles interface {
	HeldNearest(account locks.AccountID, country string, near uint32) ([]uint32, clicks.BoardID, error)
}

func New(tiles Tiles, grounds lockmessage.Grounds) GetHeldTilesOfHandler {
	return GetHeldTilesOfHandler{tiles: tiles, grounds: grounds}
}

type GetHeldTilesOfHandler struct {
	tiles   Tiles
	grounds lockmessage.Grounds
}

func (h GetHeldTilesOfHandler) GetHeldTilesOf(
	_ context.Context,
	req *connect.Request[planetv1.GetHeldTilesOfRequest],
) (*connect.Response[planetv1.GetHeldTilesOfResponse], error) {
	holder, err := locks.AccountIDOf(req.Msg.GetHolderAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	tiles, at, err := h.tiles.HeldNearest(holder, req.Msg.GetCountryId(), req.Msg.GetNearTileId())
	if err != nil {
		return nil, lockmessage.ToConnect(err, connect.CodeFailedPrecondition) //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	board, err := lockmessage.BoardName(h.grounds, at)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.GetHeldTilesOfResponse{Board: board, TileIds: tiles}), nil
}
