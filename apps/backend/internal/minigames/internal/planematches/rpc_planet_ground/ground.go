package rpc_planet_ground

import (
	"context"
	"fmt"
	"sync"
	"time"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

const askTimeout = 5 * time.Second

type Planet interface {
	GetProvinceGround(
		ctx context.Context,
		req *connect.Request[planetv1.GetProvinceGroundRequest],
	) (*connect.Response[planetv1.GetProvinceGroundResponse], error)
}

type ground struct {
	world   []planes.WorldTile
	spacing float64
}

func New(planet Planet) *Grounds {
	return &Grounds{planet: planet, known: map[minigame.Province]ground{}}
}

type Grounds struct {
	planet Planet

	mu    sync.Mutex
	known map[minigame.Province]ground
}

var _ planematches.Grounds = (*Grounds)(nil)

func (g *Grounds) Ground(ctx context.Context, province minigame.Province) ([]planes.WorldTile, float64, error) {
	g.mu.Lock()
	found, ok := g.known[province]
	g.mu.Unlock()
	if ok {
		return found.world, found.spacing, nil
	}

	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	res, err := g.planet.GetProvinceGround(ctx, connect.NewRequest(&planetv1.GetProvinceGroundRequest{
		Board: province.Board, ProvinceId: uint32(province.ID),
	}))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to ask the planet module for the ground of province %d on %s: %w",
			province.ID, province.Board, err)
	}
	found = ground{spacing: res.Msg.GetSpacing(), world: make([]planes.WorldTile, 0, len(res.Msg.GetTiles()))}
	for _, tile := range res.Msg.GetTiles() {
		point := tile.GetPoint()
		found.world = append(found.world, planes.WorldTile{
			Point: planes.Vec3{X: point.GetX(), Y: point.GetY(), Z: point.GetZ()}, Inside: tile.GetInside(),
		})
	}

	g.mu.Lock()
	g.known[province] = found
	g.mu.Unlock()
	return found.world, found.spacing, nil
}
