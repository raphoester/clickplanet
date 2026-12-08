package ground

import "github.com/raphoester/countryclicker-backend/internal/shared/cpcolls"

// Neighbours is every tile next to tile on the lattice: no bridge, so a walk on them never crosses the sea.
func (g *Ground) Neighbours(tile Tile) []Tile {
	ids := g.geography.Neighbours(uint32(tile))
	tiles := make([]Tile, len(ids))
	for i, id := range ids {
		tiles[i] = Tile(id)
	}
	return tiles
}

// OnEdge is whether tile has fewer neighbours than a hexagon: a coast, a lake's shore or a lattice corner.
func (g *Ground) OnEdge(tile Tile) bool {
	return len(g.geography.Neighbours(uint32(tile))) < MaxDegree
}

// Disc is every tile within rings steps of the centre on the lattice, the centre left out, nearest ring first:
// ClickPlanet's clicks.Disc. Rings 1, 2 and 3 hold 6, 18 and 36 tiles inland, fewer at a coast.
func (g *Ground) Disc(centre Tile, rings int) []Tile {
	seen := cpcolls.NewSet(centre)
	disc := make([]Tile, 0, 6*rings*(rings+1)/2)
	ring := []Tile{centre}
	for range rings {
		var next []Tile
		for _, tile := range ring {
			for _, neighbour := range g.Neighbours(tile) {
				if seen.Contains(neighbour) {
					continue
				}
				seen.Add(neighbour)
				next = append(next, neighbour)
			}
		}
		disc = append(disc, next...)
		ring = next
	}
	return disc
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
