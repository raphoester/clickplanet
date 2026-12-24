package organism

import (
	"cmp"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	divisionHearts = 10
	divisionArea   = divisionHearts * compactSize
	divisionRest   = int(10 * time.Minute / Period)
	landingBuffer  = int(5 * time.Minute / Period)
	vacancyBeats   = int(time.Hour / Period)
	oldGround      = 24 * vacancyBeats
	nearCentre     = .9921265 // 800 km on Earth
)

// Division borrows a normal launch window. Until the last beat the
// destination is a promise only. No donor is locked or taken off the map.
type division struct {
	Crowded, Stale   bool
	Population, Rest int
	Site             uint32 // only this cohort keeps the five-minute buffer
	Target           formation
	// Active tiles in the old footprint may be reclaimed by players.
	// Autonomous growth leaves them alone for an hour.
	Vacated map[uint32]int
}

func (d *division) travelling() bool { return d.Target[0] != 0 }

func (d *division) ready(total int) bool {
	return d.Rest == 0 && total >= max(2*divisionHearts, d.Population)
}

// Show the operator a recovery requirement only while it limits a
// second departure. There is no countdown to a guaranteed launch.
func (v *Invasion) GroupRecovery() (beats, population int) {
	if v.motion == nil {
		return 0, 0
	}
	d := &v.motion.division
	if d.Rest == 0 && len(v.Hearts) >= d.Population {
		return 0, 0
	}
	return d.Rest, d.Population
}

func (d *division) advance(beat int, active bool) {
	if active && d.Rest > 0 {
		d.Rest--
	}
	for id, until := range d.Vacated {
		if until <= beat {
			delete(d.Vacated, id)
		}
	}
}

// Evaluate at a launch opportunity, never on a click. Count physical
// neighbours, not descendants of the same original landing. Sample at
// most 256 centres on exceptionally large boards, in stable tile order.
func (v *Invasion) divisionSource(groups []*basin) []*basin {
	d := &v.motion.division
	if !d.ready(len(groups)) {
		return nil
	}
	var crowded, oldest *basin
	var peak, old, mostOld int
	ages := make(map[*basin]int)
	stride := (len(groups) + 255) / 256
	for i, g := range groups {
		root := g.root()
		if v.Beat >= oldGround {
			for _, id := range g.cells {
				if v.Beat-v.Cells[id].Born >= oldGround {
					ages[root]++
					old++
				}
			}
			if ages[root] > mostOld {
				oldest, mostOld = root, ages[root]
			}
		}
		if i%stride != 0 {
			continue
		}
		n := 0
		for _, other := range groups {
			if other.root() == root && v.motion.ground.Proximity(g.heart.Tile, other.heart.Tile) >= nearCentre {
				n++
			}
		}
		if n > peak {
			crowded, peak = root, n
		}
	}
	// A single death on the threshold must not reverse the strategy.
	d.Crowded = 10*peak > 7*len(groups) || d.Crowded && 10*peak >= 6*len(groups)
	d.Stale = 10*old > 2*len(v.Cells) || d.Stale && 10*old >= len(v.Cells)
	root := crowded
	if !d.Crowded {
		if !d.Stale {
			return nil
		}
		root = oldest
	}
	var source []*basin
	for _, g := range groups {
		if g.root() == root {
			source = append(source, g)
		}
	}
	// Never turn the source into a smaller outpost than the one it sends.
	if len(source) < 2*divisionHearts {
		return nil
	}
	return source
}

type parcel struct {
	heart *Heart
	tiles [compactSize]uint32
	old   int
}

// Move only intact, fully paid cores. Never refill a damaged lobe,
// swallow a nest or cut a sea route in order to round up the ten.
func (v *Invasion) parcel(g *basin) (parcel, bool) {
	h := g.heart
	if !h.Mature || h.Nest != 0 || len(g.buds) != 0 || h.Reserve < matureReserve ||
		v.Beat-h.Wounded <= quietBeats || h.Moved == v.Beat || v.inTransit(h) || h.Tile == v.motion.Charge {
		return parcel{}, false
	}
	disk, ok := v.disk(h.Tile)
	if !ok {
		return parcel{}, false
	}
	p := parcel{heart: h}
	copy(p.tiles[:], disk[:compactSize])
	for _, id := range p.tiles {
		c := v.Cells[id]
		if c == nil || c.Core != h.Tile || c.Source != h.Tile || c.Isolated != 0 || c.Sap != 0 ||
			c.Investment != 0 || len(v.sea.anchors[id]) != 0 || id != h.Tile && (c.HP != Armor || c.Thin) {
			return parcel{}, false
		}
		if v.Beat-c.Born >= oldGround {
			p.old++
		}
	}
	return p, true
}

func (v *Invasion) passengers(source []*basin, leader *basin) []parcel {
	if len(source) < 2*divisionHearts || source[0].root() != leader.root() {
		return nil
	}
	var pool []parcel
	size := 0
	for _, g := range source {
		size += len(g.cells)
		if p, ok := v.parcel(g); ok {
			pool = append(pool, p)
		}
	}
	if len(pool) < divisionHearts {
		return nil
	}
	slices.SortFunc(pool, func(a, b parcel) int {
		if v.motion.division.Stale && a.old != b.old {
			return b.old - a.old
		}
		return cmp.Or(b.heart.Reserve-a.heart.Reserve, cmp.Compare(a.heart.Tile, b.heart.Tile))
	})
	pool = pool[:divisionHearts]
	// Removing several individually safe cores can still cut an isthmus.
	// Check the entire withdrawal as one operation, including live bridges.
	seen := cpcolls.NewSetWithCapacity[uint32](size)
	for _, p := range pool {
		seen.Add(p.tiles[:]...)
	}
	q := make([]uint32, 1, size-divisionArea)
	q[0] = leader.heart.Tile
	seen.Add(q[0])
	for i := 0; i < len(q); i++ {
		for _, id := range v.connected(q[i]) {
			if v.Cells[id] != nil && !seen.Contains(id) {
				seen.Add(id)
				q = append(q, id)
			}
		}
	}
	if len(q) != size-divisionArea {
		return nil
	}
	return pool
}

// The common recovery clock runs only while migration is allowed.
// Each arriving adult keeps its own energy, even below the buffer.
func (v *Invasion) conserving(h *Heart) bool {
	m := v.motion
	if m == nil || m.division.Rest <= divisionRest-landingBuffer || h.Home != m.division.Site || h.Moved == 0 {
		return false
	}
	c := m.colonies[h.Home]
	return c != nil && c.Arrived == h.Moved
}
