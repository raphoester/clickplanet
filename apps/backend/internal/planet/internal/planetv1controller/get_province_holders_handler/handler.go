package get_province_holders_handler

import (
	"cmp"
	"context"
	"errors"
	"math"
	"slices"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/stakemessage"
)

type Tiles interface {
	ProvinceHoldings(province clicks.ProvinceID) ([]clicks.Holding, clicks.BoardID, bool)
}

func New(tiles Tiles, grounds stakemessage.Grounds) GetProvinceHoldersHandler {
	return GetProvinceHoldersHandler{tiles: tiles, grounds: grounds}
}

type GetProvinceHoldersHandler struct {
	tiles   Tiles
	grounds stakemessage.Grounds
}

var errUnknownProvince = errors.New("province id out of range")

func (h GetProvinceHoldersHandler) GetProvinceHolders(
	_ context.Context,
	req *connect.Request[planetv1.GetProvinceHoldersRequest],
) (*connect.Response[planetv1.GetProvinceHoldersResponse], error) {
	province := req.Msg.GetProvinceId()
	if province == uint32(clicks.NoProvince) || province > math.MaxUint16 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errUnknownProvince)
	}
	holdings, at, known := h.tiles.ProvinceHoldings(clicks.ProvinceID(province))
	if !known {
		return nil, connect.NewError(connect.CodeInvalidArgument, errUnknownProvince)
	}
	board, err := stakemessage.BoardName(h.grounds, at)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	holders := make([]*planetv1.LandmassHolder, 0, len(holdings))
	for _, holding := range holdings {
		holders = append(holders, &planetv1.LandmassHolder{
			AccountId: holding.Account.String(), CountryId: holding.Flag, Tiles: uint32(holding.Tiles), //nolint:gosec // at most the tiles of one province.
		})
	}
	slices.SortFunc(holders, func(a, b *planetv1.LandmassHolder) int {
		return cmp.Or(
			cmp.Compare(b.GetTiles(), a.GetTiles()),
			cmp.Compare(a.GetAccountId(), b.GetAccountId()),
			cmp.Compare(a.GetCountryId(), b.GetCountryId()),
		)
	})
	return connect.NewResponse(&planetv1.GetProvinceHoldersResponse{Board: board, Holders: holders}), nil
}
