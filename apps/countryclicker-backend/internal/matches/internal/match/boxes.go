package match

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
)

const (
	// A box drops on neutral ground at most this many steps from a nation's land.
	boxReach = 4
	// A front is the ground this many steps from a tile where two nations meet, on both sides.
	frontSteps = 2
)

// Dropped is the boxes a tick dropped on the map.
type Dropped struct {
	Tiles []ground.Tile
}

// drop puts a box on the map each time BoxEvery of the match has played, while fewer than BoxesMax lie on it: near a
// front at the rules' share while there is one, else on neutral ground near a nation's land. Never on a capital or next
// to one, where it would hide the capital's shields.
func (m *Match) drop(now time.Time, random *rand.Rand) (Dropped, bool) {
	due := m.dropsAt(m.endsAt.Sub(now))
	var dropped Dropped
	for ; m.drops < due; m.drops++ {
		if m.Boxes() >= m.rules.Loot.BoxesMax {
			continue
		}
		tile, ok := m.boxSpot(random)
		if !ok {
			continue
		}
		m.boxes[tile-1] = true
		dropped.Tiles = append(dropped.Tiles, tile)
	}
	return dropped, len(dropped.Tiles) > 0
}

// dropsAt is how many drops the match has played with left on its clock.
func (m *Match) dropsAt(left time.Duration) int {
	return int((m.rules.Length - left) / m.rules.Loot.BoxEvery)
}

func (m *Match) boxSpot(random *rand.Rand) (ground.Tile, bool) {
	var held, meeting []ground.Tile
	for i, owner := range m.owners {
		if owner == 0 {
			continue
		}
		tile := ground.Tile(i + 1)
		held = append(held, tile)
		for _, other := range m.ground.Touching(tile) {
			if o := m.owners[other-1]; o != 0 && o != owner {
				meeting = append(meeting, tile)
				break
			}
		}
	}
	front := m.spots(m.ground.Spread(meeting, frontSteps), 0)
	if len(front) > 0 && random.Float64() < m.rules.Loot.FrontShare {
		return front[random.IntN(len(front))], true
	}
	near := m.spots(m.ground.Spread(held, boxReach), 1)
	if len(near) > 0 {
		return near[random.IntN(len(near))], true
	}
	if len(front) > 0 {
		return front[random.IntN(len(front))], true
	}
	return 0, false
}

// spots is every tile at least least steps away and in the walk, with no box on it, and neither a capital nor next to
// one.
func (m *Match) spots(away []int, least int) []ground.Tile {
	var spots []ground.Tile
	for i, steps := range away {
		tile := ground.Tile(i + 1)
		if steps < least || m.boxes[i] || m.byACapital(tile) {
			continue
		}
		spots = append(spots, tile)
	}
	return spots
}

func (m *Match) byACapital(tile ground.Tile) bool {
	around := append(m.ground.Neighbours(tile), tile)
	for _, nation := range m.nations {
		if slices.Contains(around, nation.Capital) {
			return true
		}
	}
	return false
}

// Boxes is how many boxes lie on the map.
func (m *Match) Boxes() int {
	count := 0
	for _, box := range m.boxes {
		if box {
			count++
		}
	}
	return count
}
