package organism

import (
	"cmp"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	smallDivisionHearts = 5
	divisionHearts      = 10
	divisionArea        = divisionHearts * compactSize
	divisionRest        = int(10 * time.Minute / Period)
	landingBuffer       = int(5 * time.Minute / Period)
	vacancyBeats        = int(time.Hour / Period)
	oldGround           = 24 * vacancyBeats
	nearCentre          = .9921265 // 800 km on Earth
)

// Division borrows a normal launch window. Until the last beat the
// destination is a promise only. No donor is locked or taken off the map.
type division struct {
	Crowded, Stale, Dominant bool
	// Older readers require the population recorded with Site on rollback.
	// It is historical information only. Losses elsewhere never veto a move.
	Population  int
	Rest, Retry int
	Site        uint32 // only this cohort keeps the five-minute buffer
	Target      formation
	// Active tiles in the old footprint may be reclaimed by players.
	// Autonomous growth leaves them alone for an hour.
	Vacated map[uint32]int
}

func (d *division) travelling() bool { return d.Target[0] != 0 }

func (d *division) leave(id uint32, beat int) {
	if d.Vacated == nil {
		d.Vacated = make(map[uint32]int, divisionArea)
	}
	d.Vacated[id] = beat + vacancyBeats
}

func (d *division) ready(total int) bool {
	return d.Rest == 0 && total >= 2*smallDivisionHearts
}

// The clock is a minimum interval. The live source must still be safe.
func (v *Invasion) GroupRest() int {
	if v.motion == nil {
		return 0
	}
	return v.motion.division.Rest
}

func (d *division) advance(beat int, active bool) {
	if active && d.Rest > 0 {
		d.Rest--
	}
	if active && d.Retry > 0 {
		d.Retry--
	}
	for id, until := range d.Vacated {
		if until <= beat {
			delete(d.Vacated, id)
		}
	}
}

// Only the proximity search waits for a launch opportunity. Sample at
// most 256 centres on exceptionally large boards, in stable tile order.
func (v *Invasion) crowdedBody(groups []*basin) *basin {
	var crowded *basin
	peak := 0
	stride := (len(groups) + 255) / 256
	for i := 0; i < len(groups); i += stride {
		g := groups[i]
		root := g.root()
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
	d := &v.motion.division
	d.Crowded = 10*peak > 7*len(groups) || d.Crowded && 10*peak >= 6*len(groups)
	if !d.Crowded {
		return nil
	}
	return crowded
}

func (v *Invasion) divisionSource(groups []*basin) []*basin {
	if !v.motion.division.ready(len(groups)) {
		return nil
	}
	crowded := v.crowdedBody(groups)
	root := v.excessBody(groups)
	if root == nil || root.land.hearts < 2*smallDivisionHearts {
		root = crowded
	}
	// Never turn the source into a smaller outpost than the one it sends.
	if root == nil || root.land.hearts < 2*smallDivisionHearts {
		return nil
	}
	var source []*basin
	for _, g := range groups {
		if g.root() == root {
			source = append(source, g)
		}
	}
	return source
}

// A stationary adult marks the departure point. The travellers bring
// their own tissue and energy, so this heart never has to buy a birth.
func (v *Invasion) canLeadDivision(g *basin) bool {
	h := g.heart
	return h.Mature && h.Reserve >= matureReserve && h.Nest == 0 && len(g.buds) == 0 &&
		h.Moved != v.Beat && v.readyToBreed(h) && v.fullRing(h.Tile)
}

func (v *Invasion) startDivision(groups []*basin) bool {
	d := &v.motion.division
	if !d.ready(len(groups)) || d.Retry != 0 {
		return false
	}
	source := v.divisionSource(groups)
	var leader *basin
	for _, g := range source {
		if !v.canLeadDivision(g) {
			continue
		}
		if leader == nil || g.heart.Reserve > leader.heart.Reserve ||
			g.heart.Reserve == leader.heart.Reserve && g.heart.Tile < leader.heart.Tile {
			leader = g
		}
	}
	if leader != nil && v.planDivision(source, leader) {
		v.motion.Charge = leader.heart.Tile
		return true
	}
	// Bound proximity scans and formation searches even on balanced
	// maps. A paid spore can still leave during this short backoff.
	d.Retry = retryRest
	return false
}

func (v *Invasion) advanceDivision(groups []*basin) bool {
	m := v.motion
	for _, g := range groups {
		if g.heart.Tile != m.Flight.From {
			continue
		}
		if !v.canLeadDivision(g) {
			break
		}
		if m.Flight.Remaining > 1 {
			m.Flight.Remaining--
			return false
		}
		return v.divide(groups, g)
	}
	m.abort()
	return false
}

type parcel struct {
	heart *Heart
	tiles [compactSize]uint32
	old   int
}

// Move only intact, fully paid cores. Never refill a damaged lobe,
// swallow a nest or cut a sea route to fill a convoy.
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

func (v *Invasion) passengers(source []*basin, leader *basin, count int) []parcel {
	if len(source) < 2*count || source[0].root() != leader.root() {
		return nil
	}
	var pool []parcel
	size := 0
	for _, g := range source {
		size += len(g.cells)
		if g == leader {
			continue
		}
		if p, ok := v.parcel(g); ok {
			pool = append(pool, p)
		}
	}
	if len(pool) < count {
		return nil
	}
	slices.SortFunc(pool, func(a, b parcel) int {
		if v.motion.division.Stale && a.old != b.old {
			return b.old - a.old
		}
		return cmp.Or(b.heart.Reserve-a.heart.Reserve, cmp.Compare(a.heart.Tile, b.heart.Tile))
	})
	pool = pool[:count]
	if !v.canWithdraw(pool, leader.heart.Tile, size) {
		return nil
	}
	return pool
}

func (v *Invasion) canWithdraw(pool []parcel, remaining uint32, size int) bool {
	// Removing several individually safe cores can still cut an isthmus.
	// Check the entire withdrawal as one operation, including live bridges.
	seen := cpcolls.NewSetWithCapacity[uint32](size)
	for _, p := range pool {
		seen.Add(p.tiles[:]...)
	}
	want := size - len(pool)*compactSize
	q := make([]uint32, 1, want)
	q[0] = remaining
	seen.Add(q[0])
	for i := 0; i < len(q); i++ {
		for _, id := range v.connected(q[i]) {
			if v.Cells[id] != nil && !seen.Contains(id) {
				seen.Add(id)
				q = append(q, id)
			}
		}
	}
	return len(q) == want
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
