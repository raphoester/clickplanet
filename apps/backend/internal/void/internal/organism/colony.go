package organism

import (
	"cmp"
	"slices"
)

// A colony follows the descendants of a landing, even if they lose the
// original tile or join another body. A line starts at one operator site.
type colonyState struct {
	Site, Line        uint32
	Arrived, Attacked int
	Established       bool
	Shoot             shoot
}

type colony struct {
	colonyState
	// Rebuilt from the current partition. Never saved or carried over a cut.
	hearts, size        int
	pressured           bool
	successor, founding *colony
	offer, room         float64
}

func (c *colony) resting() bool { return c != nil && c.successor != nil }

// All older colonies point to the current leader. While its first shoot
// is settling, send help straight there, without crediting it twice.
func (c *colony) recipient() *colony {
	leader := c
	if c.successor != nil {
		leader = c.successor
	}
	if leader.founding != nil {
		return leader.founding
	}
	return c.successor
}

func (m *migration) found(site, line uint32, beat int) {
	m.colonies[site] = &colony{colonyState: colonyState{
		Site: site, Line: line, Arrived: beat, Established: beat == 0,
	}}
}

// Old saves and orphans born from trapped sap might have no parent.
// Normally the opening plan or the parent identifies the home directly.
func (m *migration) nearest(tile uint32) uint32 {
	best := -2.0
	var site uint32
	for id := range m.colonies {
		if score := m.ground.Proximity(tile, id); score > best || score == best && id < site {
			site, best = id, score
		}
	}
	return site
}

// Only the newest established daughter of each line takes over expansion.
// If that colony is wiped out, its surviving predecessor can advance again.
func (v *Invasion) prepareColonies(groups []*basin) {
	m := v.motion
	if m == nil {
		return
	}
	for _, c := range m.colonies {
		*c = colony{colonyState: c.colonyState, pressured: v.Beat-c.Attacked <= quietBeats}
	}
	for _, g := range groups {
		h := g.heart
		if m.colonies[h.Home] == nil {
			if len(m.colonies) == 0 {
				m.found(h.Tile, h.Tile, 0)
			}
			h.Home = m.nearest(h.Tile)
		}
		c := m.colonies[h.Home]
		g.colony = c
		c.hearts++
		c.size += len(g.cells)
		c.pressured = c.pressured || v.Beat-h.Wounded <= quietBeats
	}
	clear(m.leading)
	for id, c := range m.colonies {
		if c.hearts == 0 {
			delete(m.colonies, id)
			continue
		}
		if c.hearts >= 2 {
			c.Established = true
		}
		if old := m.leading[c.Line]; c.Established && (old == nil || c.Arrived > old.Arrived) {
			m.leading[c.Line] = c
		}
	}
	for _, c := range m.colonies {
		if next := m.leading[c.Line]; !c.Established && next != nil {
			next.founding = c
		} else if c.Established && next != c {
			c.successor = next
			c.Shoot = shoot{}
		}
	}
	if m.Wait == 0 && m.Flight.From == 0 && v.canMigrate() {
		v.planFlight(groups)
	}
	for _, g := range groups {
		if v.inTransit(g.heart) {
			// Its collectors are in the spore. Other hearts keep their
			// existing shares of the world income while it is away.
			g.body = 0
		}
	}
}

// Only fresh income can travel between colonies. Stored aid still needs a living
// path. Use the actual spare capacity of the new colony and leave the rest
// with its donors. An attack anywhere on the new front cuts this extra flow.
func (v *Invasion) redirectIncome(groups []*basin) {
	if v.motion == nil || !v.canMigrate() {
		return
	}
	for _, g := range groups {
		c, h := g.colony, g.heart
		g.shift = 0
		if c == nil || g.body == 0 {
			continue
		}
		if to := c.recipient(); to != nil {
			if !to.pressured && v.Beat-h.Wounded > quietBeats && h.Reserve >= v.growthReserve(h) &&
				len(g.injured) == 0 && len(g.buds) == 0 {
				g.shift = -g.income
				// A lone founder would otherwise live on one heart's share
				// of a world with potentially hundreds of other hearts.
				// Its parent is still expanding and keeps at least a quarter.
				if !to.Established {
					g.shift *= .75
				}
				to.offer -= g.shift
			}
		} else if !c.pressured {
			space := float64(h.Capacity()-h.Reserve) - h.Credit
			g.shift = max(0, min(g.capacity, space)-g.income)
			c.room += g.shift
		}
	}
	for _, g := range groups {
		if g.shift == 0 {
			continue
		}
		c := g.colony
		if g.shift < 0 {
			c = c.recipient()
			g.income += g.shift * min(1, c.room/c.offer)
		} else {
			g.income += g.shift * min(1, c.offer/c.room)
		}
	}
}

type Colony struct {
	Site   uint32
	Hearts int
	Phase  string
}

// Group by the historical landing, but count living hearts even between
// pulses. An intercepted birth or a dead colony leaves no navigation pin.
func (v *Invasion) Colonies() []Colony {
	m := v.motion
	if m == nil {
		return nil
	}
	counts := make(map[uint32]int, len(m.colonies))
	for _, h := range v.Hearts {
		counts[h.Home]++
	}
	out := make([]Colony, 0, len(counts))
	latest := make(map[uint32]int, len(m.colonies))
	for _, c := range m.colonies {
		if counts[c.Site] == 0 {
			continue
		}
		phase := "advancing"
		if !c.Established && counts[c.Site] < 2 {
			phase = "settling"
		} else if c.Arrived > latest[c.Line] {
			latest[c.Line] = c.Arrived
		}
		out = append(out, Colony{Site: c.Site, Hearts: counts[c.Site], Phase: phase})
	}
	for i := range out {
		c := m.colonies[out[i].Site]
		if latest[c.Line] > c.Arrived {
			out[i].Phase = "defending"
		}
	}
	slices.SortFunc(out, func(a, b Colony) int {
		return cmp.Or(cmp.Compare(m.colonies[a.Site].Arrived, m.colonies[b.Site].Arrived), cmp.Compare(a.Site, b.Site))
	})
	return out
}
