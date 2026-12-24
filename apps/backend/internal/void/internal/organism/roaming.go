package organism

import "slices"

// The two closest-heart floods meet at a seam. Join their components
// there so the next cut takes effect before XP, with no second map walk.
func (g *basin) root() *basin {
	for g.parent != nil {
		if g.parent.parent != nil {
			g.parent = g.parent.parent
		}
		g = g.parent
	}
	return g
}

func (g *basin) connect(other *basin) {
	a, b := g.root(), other.root()
	if a == b {
		return
	}
	if a.heart.Tile > b.heart.Tile {
		a, b = b, a
	}
	b.parent = a
}

const (
	moveInterval = 12 // one order per world every 18 seconds
	settleBeats  = 80
	maxForecasts = 24
)

// The brain can move a boxed-in heart to an empty pocket in its own
// living tissue. Do this before XP, breeding and income so the new
// position and the visible supply flood agree on the very same beat.
func (v *Invasion) roam(groups []*basin) bool {
	if v.motion == nil || !v.canMigrate() || v.Beat%moveInterval != 0 || len(groups) < 2 {
		return false
	}
	stuck := make(map[*basin]*basin)
	var fronts []*basin
	for _, g := range groups {
		h := g.heart
		if !h.Mature || h.Nest != 0 || len(g.buds) > 0 || v.motion.Charge == h.Tile ||
			v.Beat-h.Wounded <= quietBeats || v.inTransit(h) || v.conserving(h) || !v.fullRing(h.Tile) {
			continue
		}
		if len(g.edge) > 0 {
			if len(g.cells) >= broodSize+matureSize {
				fronts = append(fronts, g)
			}
			continue
		}
		floor, _ := nextLevel(h.Level)
		if len(g.cells) >= floor || len(g.injured) != 0 || h.Reserve < h.emergency() ||
			h.Moved != 0 && v.Beat-h.Moved < settleBeats {
			continue
		}
		root := g.root()
		// If there is only one free pocket, give the heart with the
		// smallest space requirement a chance to use it.
		if old := stuck[root]; old == nil || h.Level < old.heart.Level ||
			h.Level == old.heart.Level && len(g.cells) < len(old.cells) {
			stuck[root] = g
		}
	}
	if len(stuck) == 0 || len(fronts) == 0 {
		return false
	}
	// Largest fronts first. Within a front the flood ends at the farthest
	// cells. Bound forecasts even for a continental body with many hearts.
	slices.SortStableFunc(fronts, func(a, b *basin) int { return len(b.cells) - len(a.cells) })
	var distance map[uint32]int
	attempts := 0
	for _, front := range fronts {
		g := stuck[front.root()]
		if g == nil {
			continue
		}
		if distance == nil {
			distance = v.supplyDistances()
		}
		floor, _ := nextLevel(g.heart.Level)
		tried := 0
		for i := len(front.cells) - 1; i >= 0; i-- {
			id := front.cells[i]
			if distance[id] < 6 {
				break
			}
			if !v.canIncubate(id, front.heart.Tile) || v.nurseryCover(id) < 3 {
				continue
			}
			if v.hasRoom(id, floor, distance) {
				v.relocate(g, id)
				return true
			}
			attempts++
			if attempts >= maxForecasts {
				return false
			}
			// A tapered end can have good cover yet too little room.
			// Try another part of this front before giving up on it.
			tried++
			if tried == 3 {
				break
			}
			i -= 5
		}
	}
	return false
}

// Measure only when considering a move. One flood, shared by every
// candidate. Keeping the old heart in this flood makes the estimate
// conservative: removing it can only increase the new heart's territory.
func (v *Invasion) supplyDistances() map[uint32]int {
	q := v.Centres()
	dist := make(map[uint32]int, len(v.Cells))
	for _, id := range q {
		dist[id] = 0
	}
	for i := 0; i < len(q); i++ {
		id := q[i]
		for _, next := range v.connected(id) {
			if _, seen := dist[next]; !seen && v.Cells[next] != nil {
				dist[next] = dist[id] + 1
				q = append(q, next)
			}
		}
	}
	return dist
}

func (v *Invasion) hasRoom(to uint32, floor int, distance map[uint32]int) bool {
	q := []uint32{to}
	seen := map[uint32]int{to: 0}
	for i := 0; i < len(q); i++ {
		steps := seen[q[i]] + 1
		for _, next := range v.connected(q[i]) {
			if _, ok := seen[next]; ok || distance[next] < steps ||
				distance[next] == steps && v.Cells[next].Source < to {
				continue
			}
			if c := v.Cells[next]; c.Investment != 0 || v.Hearts[c.Source].Nest == next {
				return false
			}
			seen[next] = steps
			q = append(q, next)
			if len(q) >= floor {
				return true
			}
		}
	}
	return false
}

// Exchange a heart and an existing tile. No new claim, energy, armour
// or experience. The host sees two new generations, not a scored kill.
func (v *Invasion) relocate(g *basin, to uint32) {
	h := g.heart
	from := h.Tile
	for _, id := range g.cells {
		if c := v.Cells[id]; c.Core == from {
			c.Core = 0
		}
	}
	old, dest := v.Cells[from], v.Cells[to]
	old.HP, dest.HP = dest.HP, 0
	old.Born, dest.Born = v.Beat, v.Beat
	delete(v.Hearts, from)
	h.From, h.Tile, h.Moved = from, to, v.Beat
	v.Hearts[to] = h
	v.markCore(h)
	if c := v.motion.colonies[h.Home]; c != nil && c.Shoot.Leader == from {
		c.Shoot = shoot{Leader: to, Behind: from}
	}
}
