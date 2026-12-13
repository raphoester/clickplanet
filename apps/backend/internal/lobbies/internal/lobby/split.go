package lobby

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var ErrNoPlace = errors.New("a tile has no place on the globe")

// Where each tile is on the globe.
type Positions interface {
	Position(tile TileID) (Vec3, bool)
}

type receiver struct {
	account   AccountID
	share     uint32
	epicentre TileID
}

// Copied from planet's stakes settlement (commit 60a2446b1): each receiver's quota by its share, the tiles left over to
// the largest remainders, then each takes the tiles nearest its epicentre, the largest share first.
type split struct {
	receivers []receiver
}

func newSplit(receivers []receiver) split {
	total := uint64(0)
	for _, r := range receivers {
		total += uint64(r.share)
	}
	ordered := slices.Clone(receivers)
	if total == 0 {
		for i := range ordered {
			ordered[i].share = 1
		}
	}
	slices.SortFunc(ordered, func(a, b receiver) int {
		if c := cmp.Compare(b.share, a.share); c != 0 {
			return c
		}
		return cmp.Compare(a.account.String(), b.account.String())
	})
	return split{receivers: ordered}
}

func (s split) divide(positions Positions, losers []TileID) ([]Award, error) {
	quotas := s.quotas(len(losers))
	left := slices.Clone(losers)
	awards := make([]Award, 0, len(s.receivers))
	for i, r := range s.receivers {
		if quotas[i] == 0 {
			continue
		}
		nearest, err := nearestFirst(positions, r.epicentre, left)
		if err != nil {
			return nil, fmt.Errorf("failed to give receiver %s its tiles: %w", r.account, err)
		}
		taken := cpcolls.NewSet(nearest[:quotas[i]]...)
		awards = append(awards, Award{Account: r.account, Tiles: nearest[:quotas[i]]})
		left = slices.DeleteFunc(left, taken.Contains)
	}
	return awards, nil
}

func (s split) quotas(tiles int) []int {
	total := uint64(0)
	for _, r := range s.receivers {
		total += uint64(r.share)
	}
	quotas := make([]int, len(s.receivers))
	remainders := make([]uint64, len(s.receivers))
	given := 0
	for i, r := range s.receivers {
		part := uint64(tiles) * uint64(r.share) //nolint:gosec // a count of tiles.
		quotas[i] = int(part / total)           //nolint:gosec // at most tiles.
		remainders[i] = part % total
		given += quotas[i]
	}
	order := make([]int, len(s.receivers))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(remainders[b], remainders[a]) })
	for _, i := range order[:tiles-given] {
		quotas[i]++
	}
	return quotas
}

func nearestFirst(positions Positions, near TileID, tiles []TileID) ([]TileID, error) {
	centre, ok := positions.Position(near)
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrNoPlace, near)
	}
	type distance struct {
		tile  TileID
		along float64
	}
	distances := make([]distance, len(tiles))
	for i, tile := range tiles {
		at, ok := positions.Position(tile)
		if !ok {
			return nil, fmt.Errorf("%w: %d", ErrNoPlace, tile)
		}
		distances[i] = distance{tile: tile, along: at.dot(centre)}
	}
	slices.SortFunc(distances, func(a, b distance) int {
		if c := cmp.Compare(b.along, a.along); c != 0 {
			return c
		}
		return cmp.Compare(a.tile, b.tile)
	})
	sorted := make([]TileID, len(distances))
	for i, d := range distances {
		sorted[i] = d.tile
	}
	return sorted, nil
}
