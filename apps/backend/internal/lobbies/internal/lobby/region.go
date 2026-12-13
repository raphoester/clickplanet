package lobby

import (
	"errors"
	"fmt"
)

var ErrRegion = errors.New("this region cannot hold a battle")

type Vec3 struct{ X, Y, Z float64 }

func (v Vec3) dot(o Vec3) float64 { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

type GroundTile struct {
	Tile   TileID
	Point  Vec3
	Inside bool
}

// A province of the board in play, and how much of it the organiser holds.
type Region struct {
	Board    string
	Province uint32
	Tiles    uint32
	Held     uint32
	// The tile of the province nearest its middle: the organiser's bet is around it.
	Centre TileID
}

func RegionOf(board string, province uint32, ground []GroundTile, held uint32) (Region, error) {
	var sum Vec3
	inside := uint32(0)
	for _, tile := range ground {
		if tile.Inside {
			sum = Vec3{sum.X + tile.Point.X, sum.Y + tile.Point.Y, sum.Z + tile.Point.Z}
			inside++
		}
	}
	if board == "" || inside == 0 {
		return Region{}, fmt.Errorf("%w: province %d has no tile on board %q", ErrRegion, province, board)
	}
	var centre TileID
	best := 0.0
	for _, tile := range ground {
		if !tile.Inside {
			continue
		}
		along := tile.Point.dot(sum)
		if centre == 0 || along > best || (along == best && tile.Tile < centre) {
			centre, best = tile.Tile, along
		}
	}
	return Region{Board: board, Province: province, Tiles: inside, Held: held, Centre: centre}, nil
}

func (r Rules) checkRegion(region Region) error {
	if region.Tiles < r.leastRegionTiles {
		return fmt.Errorf("%w: %d tiles, at least %d", ErrRegion, region.Tiles, r.leastRegionTiles)
	}
	if uint64(region.Held)*100 <= uint64(region.Tiles)*uint64(r.regionSharePercent) {
		return fmt.Errorf("%w: the organiser holds %d of %d tiles, more than %d%% needed",
			ErrRegion, region.Held, region.Tiles, r.regionSharePercent)
	}
	return nil
}
