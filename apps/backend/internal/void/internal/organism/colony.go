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
	Fallen            uint32 // first casualty of a raid awaiting the next pulse
	Established       bool
	Shoot             shoot
}

type colony struct {
	colonyState
	// Rebuilt from the current partition. Never saved or carried over a cut.
	hearts, size int
}

// A colony reduced to one heart gets the same priority as a new one.
func (c *colony) needsPair() bool {
	return c.hearts < 2
}

func (c *colony) rebuilding() bool {
	return c.needsPair() || c.size < broodSize+matureSize
}

func (c *colony) underAttack(beat int) bool {
	return c.Attacked > 0 && beat-c.Attacked <= quietBeats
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

// Family records survive a separation. Circulation is calculated from the
// current state of each heart, independently of its line or arrival order.
func (v *Invasion) prepareColonies(groups []*basin) {
	m := v.motion
	if m == nil {
		return
	}
	for _, c := range m.colonies {
		*c = colony{colonyState: c.colonyState}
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
	}
	for id, c := range m.colonies {
		if c.hearts == 0 {
			delete(m.colonies, id)
			continue
		}
		if c.hearts >= 2 {
			c.Established = true
		}
	}
	for _, g := range groups {
		if v.inTransit(g.heart) {
			// Keep its commitment intact without redistributing its share.
			g.body = 0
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
		if c.underAttack(v.Beat) {
			out[i].Phase = "defending"
		} else if latest[c.Line] > c.Arrived {
			out[i].Phase = "growing"
		}
	}
	slices.SortFunc(out, func(a, b Colony) int {
		return cmp.Or(cmp.Compare(m.colonies[a.Site].Arrived, m.colonies[b.Site].Arrived), cmp.Compare(a.Site, b.Site))
	})
	return out
}
