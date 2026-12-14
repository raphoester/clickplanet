package rpc_planet_region

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

type Planet interface {
	GetProvinceHolders(
		ctx context.Context, req *connect.Request[planetv1.GetProvinceHoldersRequest],
	) (*connect.Response[planetv1.GetProvinceHoldersResponse], error)
	GetProvinceGround(
		ctx context.Context, req *connect.Request[planetv1.GetProvinceGroundRequest],
	) (*connect.Response[planetv1.GetProvinceGroundResponse], error)
}

func New(planet Planet) Regions {
	return Regions{planet: planet}
}

// Regions reads a province of the board in play, and how much of it the organiser holds under every flag.
type Regions struct {
	planet Planet
}

func (r Regions) RegionOf(ctx context.Context, organiser clash.AccountID, province uint32) (clash.Region, error) {
	holders, err := r.planet.GetProvinceHolders(ctx, connect.NewRequest(&planetv1.GetProvinceHoldersRequest{
		ProvinceId: province,
	}))
	if code := connect.CodeOf(err); code == connect.CodeInvalidArgument || code == connect.CodeNotFound {
		return clash.Region{}, fmt.Errorf("%w: %w", clash.ErrRegion, err)
	}
	if err != nil {
		return clash.Region{}, fmt.Errorf("failed to ask planet who holds province %d: %w", province, err)
	}
	held := uint32(0)
	for _, holder := range holders.Msg.GetHolders() {
		if holder.GetAccountId() == organiser.String() {
			held += holder.GetTiles()
		}
	}
	board := holders.Msg.GetBoard()
	ground, err := r.planet.GetProvinceGround(ctx, connect.NewRequest(&planetv1.GetProvinceGroundRequest{
		Board: board, ProvinceId: province,
	}))
	if connect.CodeOf(err) == connect.CodeNotFound {
		return clash.Region{}, fmt.Errorf("%w: %w", clash.ErrRegion, err)
	}
	if err != nil {
		return clash.Region{}, fmt.Errorf("failed to ask planet for the ground of province %d: %w", province, err)
	}
	tiles := make([]clash.GroundTile, 0, len(ground.Msg.GetTiles()))
	for _, tile := range ground.Msg.GetTiles() {
		at := tile.GetPoint()
		tiles = append(tiles, clash.GroundTile{
			Tile: clash.TileID(tile.GetTileId()), Point: clash.Vec3{X: at.GetX(), Y: at.GetY(), Z: at.GetZ()},
			Inside: tile.GetInside(),
		})
	}
	return clash.RegionOf(board, province, tiles, held) //nolint:wrapcheck // it names the province.
}
