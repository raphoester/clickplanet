package ground

import (
	"slices"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpcolls"
)

// Neighbours is every tile next to tile on the lattice: no bridge, so a walk on them never crosses the sea.
func (g *Ground) Neighbours(tile Tile) []Tile {
	return g.neighbours.of(tile)
}

// OnEdge is whether tile has fewer neighbours than a hexagon: a coast, a lake's shore or a lattice corner.
func (g *Ground) OnEdge(tile Tile) bool {
	return len(g.geography.Neighbours(uint32(tile))) < MaxDegree
}

// Disc is every tile within rings steps of the centre on the lattice, the centre left out, nearest ring first:
// ClickPlanet's clicks.Disc. Rings 1, 2 and 3 hold 6, 18 and 36 tiles inland, fewer at a coast.
// The list is the board's own for rings up to keptRings: never write to it.
func (g *Ground) Disc(centre Tile, rings int) []Tile {
	switch {
	case rings <= 0:
		return nil
	case rings == 1:
		ring := len(g.Neighbours(centre))
		return g.discs.of(centre)[:ring:ring]
	case rings == keptRings:
		return g.discs.of(centre)
	}
	return g.walkDisc(centre, rings)
}

// The discs the board keeps, in rings: a bomb's and a virus's, and a spread's, the first of them.
const keptRings = 2

func (g *Ground) walkDisc(centre Tile, rings int) []Tile {
	all := make([]Tile, 1, 1+3*rings*(rings+1))
	all[0] = centre
	previous, ring := 0, 0
	for range rings {
		end := len(all)
		for _, tile := range all[ring:end] {
			for _, neighbour := range g.Neighbours(tile) {
				// A tile next to a ring is in the ring before it, in it, or in the next: only those are looked through.
				if !slices.Contains(all[previous:], neighbour) {
					all = append(all, neighbour)
				}
			}
		}
		previous, ring = ring, end
	}
	return all[1:]
}

// Near is whether a tile within steps of from, as a take walks (its neighbours and its bridges), passes the test:
// from itself is 0 steps away.
func (g *Ground) Near(from Tile, steps int, test func(Tile) bool) bool {
	if test(from) {
		return true
	}
	seen := cpcolls.NewSet(from)
	ring := []Tile{from}
	for range steps {
		var next []Tile
		for _, tile := range ring {
			for _, other := range g.Touching(tile) {
				if seen.Contains(other) {
					continue
				}
				if test(other) {
					return true
				}
				seen.Add(other)
				next = append(next, other)
			}
		}
		ring = next
	}
	return false
}

// Spread is the tiles within steps of any of the tiles, as a take walks, with how many steps away each is: 0 for the
// tiles themselves. Indexed by tile-1; -1 for a tile further.
func (g *Ground) Spread(from []Tile, steps int) []int {
	away := make([]int, g.Tiles())
	for i := range away {
		away[i] = -1
	}
	ring := make([]Tile, 0, len(from))
	for _, tile := range from {
		if away[tile-1] < 0 {
			away[tile-1] = 0
			ring = append(ring, tile)
		}
	}
	for step := 1; step <= steps; step++ {
		var next []Tile
		for _, tile := range ring {
			for _, other := range g.Touching(tile) {
				if away[other-1] >= 0 {
					continue
				}
				away[other-1] = step
				next = append(next, other)
			}
		}
		ring = next
	}
	return away
}
