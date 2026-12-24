package get_held_tiles_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lockmessage"
)

type Tiles interface {
	HeldNearest(account locks.AccountID, country string, near uint32) ([]uint32, clicks.BoardID, error)
}

type Flags interface {
	Allegiance(ctx context.Context, account allegiances.Account) (*planetv1.GetAllegianceResponse, error)
}

func New(tiles Tiles, flags Flags, grounds lockmessage.Grounds) GetHeldTilesHandler {
	return GetHeldTilesHandler{tiles: tiles, flags: flags, grounds: grounds}
}

type GetHeldTilesHandler struct {
	flags   Flags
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
	flag, err := h.flags.Allegiance(ctx, allegiances.AccountOf(clicks.PayerOf(ctx)))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	country := flag.GetAllegiance().GetCountryId()
	if country == "" || flag.GetAllegiance().GetClosed() || flag.GetAllegiance().GetPolicy().GetNoStakes() {
		return connect.NewResponse(&planetv1.GetHeldTilesResponse{}), nil
	}
	tiles, at, err := h.tiles.HeldNearest(account, country, req.Msg.GetNearTileId())
	if err != nil {
		return nil, lockmessage.ToConnect(err, connect.CodeFailedPrecondition) //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	board, err := lockmessage.BoardName(h.grounds, at)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.GetHeldTilesResponse{Board: board, TileIds: tiles}), nil
}
