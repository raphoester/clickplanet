package get_held_tiles_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/stakemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
)

type Tiles interface {
	HeldNearest(account stakes.AccountID, epicentre uint32) ([]uint32, clicks.BoardID, error)
}

func New(config stakes.Config, tiles Tiles, grounds stakemessage.Grounds) GetHeldTilesHandler {
	return GetHeldTilesHandler{config: config, tiles: tiles, grounds: grounds}
}

type GetHeldTilesHandler struct {
	config  stakes.Config
	tiles   Tiles
	grounds stakemessage.Grounds
}

func (h GetHeldTilesHandler) GetHeldTiles(
	ctx context.Context,
	req *connect.Request[planetv1.GetHeldTilesRequest],
) (*connect.Response[planetv1.GetHeldTilesResponse], error) {
	if !h.config.Enabled {
		return nil, connect.NewError(connect.CodeFailedPrecondition, stakes.ErrOff)
	}
	account, err := stakes.AccountIDOf(clicks.PayerOf(ctx).Account)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	tiles, at, err := h.tiles.HeldNearest(account, req.Msg.GetEpicentreTileId())
	if err != nil {
		return nil, stakemessage.ToConnect(err, connect.CodeFailedPrecondition) //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	board, err := stakemessage.BoardName(h.grounds, at)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.GetHeldTilesResponse{Board: board, TileIds: tiles}), nil
}
