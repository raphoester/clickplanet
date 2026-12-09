package ground

import "math"

// Unwalked is the steps of a tile no walk from the start reaches.
const Unwalked = math.MaxUint16

// StepsFrom is the steps a take walks from tile to every tile, its neighbours and bridges, indexed by tile-1: Unwalked
// for a tile across the sea with no bridge. It is the board's, computed once a tile and shared: never write to it.
func (g *Ground) StepsFrom(tile Tile) []uint16 {
	g.walksMu.Lock()
	defer g.walksMu.Unlock()
	if steps, ok := g.walks[tile]; ok {
		return steps
	}
	steps := make([]uint16, g.Tiles())
	for i := range steps {
		steps[i] = Unwalked
	}
	steps[tile-1] = 0
	ring := []Tile{tile}
	for step := uint16(1); len(ring) > 0; step++ {
		var next []Tile
		for _, at := range ring {
			for _, other := range g.Touching(at) {
				if steps[other-1] == Unwalked {
					steps[other-1] = step
					next = append(next, other)
				}
			}
		}
		ring = next
	}
	g.walks[tile] = steps
	return steps
}
