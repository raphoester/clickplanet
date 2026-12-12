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
	// A bot sees a box at most this many steps from a tile it can reach.
	lootSight = 4
)

// A match has few boxes. Keep just their tiles, in the order sent to the
// page and saved between restarts. All bots share the same distances.
type boxField struct {
	tiles []ground.Tile
	steps []uint8
	valid bool
}

func (b *boxField) at(tile ground.Tile) bool {
	_, found := slices.BinarySearch(b.tiles, tile)
	return found
}

func (b *boxField) snapshot() []ground.Tile {
	return append([]ground.Tile(nil), b.tiles...)
}

func (b *boxField) set(tile ground.Tile, present bool) {
	i, found := slices.BinarySearch(b.tiles, tile)
	if found == present {
		return
	}
	if present {
		b.tiles = slices.Insert(b.tiles, i, tile)
	} else {
		b.tiles = slices.Delete(b.tiles, i, i+1)
	}
	b.valid = false
}

// distances walks out from all boxes together, across bridges too. Zero
// means out of sight, one means the tile itself holds a box.
func (b *boxField) distances(g *ground.Ground) []uint8 {
	if b.valid {
		return b.steps
	}
	if b.steps == nil {
		b.steps = make([]uint8, g.Tiles())
	} else {
		clear(b.steps)
	}
	queue := slices.Clone(b.tiles)
	for _, tile := range queue {
		b.steps[tile-1] = 1
	}
	for i := 0; i < len(queue); i++ {
		tile := queue[i]
		steps := b.steps[tile-1]
		if steps > lootSight {
			break
		}
		for _, other := range g.Touching(tile) {
			if b.steps[other-1] == 0 {
				b.steps[other-1] = steps + 1
				queue = append(queue, other)
			}
		}
	}
	b.valid = true
	return b.steps
}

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
		m.boxes.set(tile, true)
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
		if steps < least || m.boxes.at(tile) || m.byACapital(tile) {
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
	return len(m.boxes.tiles)
}
