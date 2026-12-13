package province_ground_query

import (
	"errors"
	"fmt"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var (
	ErrNoBoard    = errors.New("this app carries no such board")
	ErrNoProvince = errors.New("the board has no such province")
)

type Grounds interface {
	Ground(name clicks.BoardName) (*clicks.Ground, error)
}

func NewMemoryQuery(grounds Grounds) MemoryQuery {
	return MemoryQuery{grounds: grounds}
}

type MemoryQuery struct {
	grounds Grounds
}

func (q MemoryQuery) Ground(board clicks.BoardName, province clicks.ProvinceID) (*planetv1.GetProvinceGroundResponse, error) {
	ground, err := q.grounds.Ground(board)
	if errors.Is(err, eras.ErrNotCarried) {
		return nil, fmt.Errorf("%w: %s", ErrNoBoard, board)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to build the ground of board %s: %w", board, err)
	}
	inside := ground.Provinces().TilesOf(province)
	if len(inside) == 0 {
		return nil, fmt.Errorf("%w: %d on %s", ErrNoProvince, province, board)
	}

	geography := ground.Geography()
	answer := &planetv1.GetProvinceGroundResponse{Spacing: ground.Spacing()}
	seen := cpcolls.NewSetWithCapacity[uint32](len(inside) * 2)
	add := func(tile uint32, in bool) {
		if seen.Contains(tile) {
			return
		}
		seen.Add(tile)
		at, _ := geography.Position(tile)
		answer.Tiles = append(answer.Tiles, &planetv1.GroundTile{
			TileId: tile, Point: &planetv1.GlobePoint{X: at.X, Y: at.Y, Z: at.Z}, Inside: in,
		})
	}
	for _, tile := range inside {
		add(tile, true)
	}
	for _, tile := range inside {
		for _, next := range geography.Neighbours(tile) {
			add(next, false)
		}
	}
	return answer, nil
}
