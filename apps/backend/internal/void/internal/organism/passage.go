package organism

import "slices"

// A passage consists of independent pairs of coastal anchors. Only live
// filaments carry sap. A potential pair is never a land neighbour.
type Passage [][2]uint32

const (
	MaxFilaments = 24
	ChargeBeats  = 4
	TravelBeats  = 4
	Budding      = ChargeBeats + TravelBeats + 1
)

// A paid bud waits at Budding while the coast prepares. Once a departure
// is set, Remaining counts down to landfall. The last TravelBeats are
// spent at sea. At zero both anchors conduct sap in either direction.
type Filament struct {
	From, To  uint32
	Remaining int
}

type lane struct {
	ends [2]uint32
	tide *tide
	Filament
	cut int // beat of the last broken live filament, for rescue only
}

// Each passage has its own departure clock. A cell can fund one of the
// strands, but there is no master anchor or all-or-nothing launch gate.
type tide struct {
	lanes           []*lane
	paid, departure int
}

type sea struct {
	clock   int
	tides   []*tide
	lanes   []*lane
	anchors map[uint32][]*lane
}

func newSea(chart []Passage) sea {
	if len(chart) == 0 {
		return sea{}
	}
	s := sea{anchors: make(map[uint32][]*lane)}
	for _, strip := range chart {
		cycle := &tide{}
		s.tides = append(s.tides, cycle)
		for _, ends := range strip {
			l := &lane{ends: ends, tide: cycle}
			cycle.lanes = append(cycle.lanes, l)
			s.lanes = append(s.lanes, l)
			for _, id := range ends {
				s.anchors[id] = append(s.anchors[id], l)
			}
		}
	}
	return s
}

func (l *lane) other(id uint32) uint32 {
	if id == l.ends[0] {
		return l.ends[1]
	}
	return l.ends[0]
}

func (l *lane) live() bool { return l.From != 0 && l.Remaining == 0 }

// Only circulation uses this graph. Occupation, exposure, core lobes,
// ordinary repairs and the opening wave must all stay on the land graph.
func (v *Invasion) connected(id uint32) []uint32 {
	neighbours := v.ground.Neighbours(id)
	if len(neighbours) == 6 {
		return neighbours
	}
	var joined []uint32
	for _, l := range v.sea.anchors[id] {
		if l.live() {
			if joined == nil {
				joined = slices.Clone(neighbours)
			}
			joined = append(joined, l.other(id))
		}
	}
	if joined != nil {
		return joined
	}
	return neighbours
}

func (v *Invasion) sever(id uint32) {
	for _, l := range v.sea.anchors[id] {
		if l.live() || l.cut != 0 && l.From != 0 {
			l.cut = v.Beat
		}
		l.Filament = Filament{}
	}
}

// Grow the shore two tiles deep while assembling a volley. A missing
// anchor at the end of the beach may need a second inland neighbour first.
func (v *Invasion) coastPriority(id uint32) int {
	if len(v.sea.anchors) == 0 {
		return 0
	}
	waiting := func(t uint32) bool {
		for _, l := range v.sea.anchors[t] {
			if l.tide.paid > 0 && l.From == 0 && v.site(l.other(t)) != Protected {
				return true
			}
		}
		return false
	}
	if waiting(id) {
		return 700
	}
	for _, near := range v.ground.Neighbours(id) {
		if v.Cells[near] == nil && waiting(near) && v.site(near) != Protected {
			return 500
		}
	}
	return 0
}

// Spend part of this heart's three ordinary purchases on a common
// departure. The three units already paid travel with each tip. An
// intercepted tip never takes the rest of the wave's investment with it.
func (v *Invasion) arm(g *basin) int {
	h := g.heart
	if len(v.sea.lanes) == 0 || !v.canUse(h, seaLevel) || v.Beat-h.Wounded <= 2 || !v.canExpand() {
		return 0
	}
	allowance := min(3, (h.Reserve-v.growthReserve(h))/Armor)
	if allowance <= 0 {
		return 0
	}
	spent := 0
	for _, from := range g.cells {
		if v.supply.unsupported.Contains(from) {
			continue
		}
		for _, l := range v.sea.anchors[from] {
			if l.From != 0 {
				continue
			}
			t := l.tide
			now := v.sea.clock
			if now >= t.departure && t.departure != 0 && now < t.departure+TravelBeats+ChargeBeats {
				continue
			}
			to := l.other(from)
			if _, fresh := v.Freed[to]; fresh || v.site(to) == Protected {
				continue
			}
			remaining := Budding
			if t.departure > now {
				remaining = t.departure - now + TravelBeats
			} else {
				t.paid++
			}
			l.Filament = Filament{From: from, To: to, Remaining: remaining}
			h.Reserve -= Armor
			spent++
			if spent == allowance {
				return spent
			}
		}
	}
	return spent
}

// A quiet coast builds a broad volley even when individual hearts earn
// less than one unit per beat. Every payment counts toward launch, even
// if that bud is cut. One camped or shielded tile cannot hold up the rest.
func (v *Invasion) dispatch() {
	for _, t := range v.sea.tides {
		if t.paid == 0 {
			continue
		}
		ready, waiting := 0, false
		for _, l := range t.lanes {
			switch {
			case l.Remaining == Budding:
				waiting = true
			case l.From != 0:
				ready++
			}
		}
		if !waiting {
			t.paid = 0
			continue
		}
		if ready+t.paid < len(t.lanes) && v.moreBuds(t) {
			continue
		}
		t.departure, t.paid = v.sea.clock+ChargeBeats, 0
		for _, l := range t.lanes {
			if l.Remaining == Budding {
				l.Remaining = ChargeBeats + TravelBeats
			}
		}
	}
}

// Only wait for a bud that can actually be funded. An unsupported spur
// cannot launch one, but an open shore may still be widened from inland.
func (v *Invasion) moreBuds(t *tide) bool {
	for _, l := range t.lanes {
		_, leftCut := v.Freed[l.ends[0]]
		_, rightCut := v.Freed[l.ends[1]]
		if l.From != 0 || leftCut || rightCut || v.site(l.ends[0]) == Protected || v.site(l.ends[1]) == Protected {
			continue
		}
		for _, id := range l.ends {
			if c := v.Cells[id]; c != nil {
				if c.Isolated == 0 && !v.supply.unsupported.Contains(id) && v.canUse(v.Hearts[c.Source], seaLevel) {
					return true
				}
				continue
			}
			if v.canReachShore(id) {
				return true
			}
			for _, n := range v.ground.Neighbours(id) {
				if _, cut := v.Freed[n]; !cut && v.Cells[n] == nil && v.canReachShore(n) && v.site(n) != Protected {
					return true
				}
			}
		}
	}
	return false
}

// A young neighbour cannot fund another strand. Waiting for its
// promotion here would trap an already paid volley at the shore.
func (v *Invasion) canReachShore(id uint32) bool {
	if v.landSupport(id) == 0 {
		return false
	}
	if !v.tracksLevels() {
		return true
	}
	for _, near := range v.ground.Neighbours(id) {
		if c := v.Cells[near]; c != nil && c.Isolated == 0 && !v.supply.unsupported.Contains(near) && v.canUse(v.Hearts[c.Source], seaLevel) {
			return true
		}
	}
	return false
}

// A paid tip can finish the trip while its anchor is still alive. When
// cut inland it carries the fragment's original deadline, never a new
// lease on life. The landing might reach a neighbour that still has sap.
// A temporary growth limit holds paid tips in the water. A protected
// destination cancels only its own tip. A defence fires on landfall.
func (v *Invasion) advanceSea() bool {
	if len(v.sea.lanes) == 0 {
		return false
	}
	moving := v.Power > 0 && v.canOccupy()
	if moving {
		v.sea.clock++
	}
	landed := false
	for _, l := range v.sea.lanes {
		if l.From == 0 || l.live() {
			continue
		}
		c := v.Cells[l.From]
		if c == nil || v.site(l.To) == Protected {
			l.Filament = Filament{}
			continue
		}
		if !moving || l.Remaining == Budding {
			continue
		}
		if l.Remaining > 1 {
			l.Remaining--
			continue
		}
		if !v.canOccupy() {
			continue
		}
		if v.Cells[l.To] == nil {
			landing := &Cell{HP: Armor, Hit: -2, Born: v.Beat, Source: c.Source, Isolated: c.Isolated}
			if !v.enter(l.To, landing, v.Hearts[c.Source]) {
				l.Filament = Filament{}
				continue
			}
		}
		l.Remaining = 0
		l.cut = 0
		landed = true
	}
	return landed
}

// A fragment that used to have a sea supply can reclaim a broken lane.
// It has to have living tissue at or beside its old landing. The opposite
// shore must still lead to a real heart. A missing root and the new
// filament each cost a full set of armour, with one full beat of grace.
func (v *Invasion) rescueBySea(f *fragment) {
	// Contact on the deadline is still possible. A later tip would
	// consume the parent's reserve without a chance to save this piece.
	if len(v.sea.lanes) == 0 || v.Power == 0 || !v.canOccupy() || v.Beat+TravelBeats > f.oldest+Necrosis {
		return
	}
	for _, id := range f.cells {
		if v.rescueAt(f, id) {
			return
		}
		for _, n := range v.ground.Neighbours(id) {
			if v.Cells[n] == nil && v.rescueAt(f, n) {
				return
			}
		}
	}
}

func (v *Invasion) rescueAt(f *fragment, to uint32) bool {
	for _, l := range v.sea.anchors[to] {
		if l.cut == 0 || l.From != 0 || v.Beat-l.cut <= 1 || v.Beat-l.cut > Necrosis || v.site(to) == Protected {
			continue
		}
		from := l.other(to)
		source := v.Cells[from]
		if source == nil {
			if v.site(from) == Protected {
				continue
			}
			for _, n := range v.ground.Neighbours(from) {
				if c := v.Cells[n]; c != nil && c.Isolated == 0 && c.Born < v.Beat && v.canUse(v.Hearts[c.Source], seaLevel) {
					source = c
					break
				}
			}
		}
		if source == nil || source.Isolated != 0 {
			continue
		}
		h := v.Hearts[source.Source]
		cost := Armor
		if v.Cells[from] == nil {
			cost += Armor
		}
		sap := min(f.sap, Armor)
		if !v.canUse(h, seaLevel) || h.spendable() < cost-sap || v.inTransit(h) {
			continue
		}
		v.spend(f, sap)
		h.Reserve -= cost - sap
		if v.Cells[from] == nil && !v.enter(from, &Cell{HP: Armor, Born: v.Beat, Hit: -2, Source: h.Tile}, h) {
			return false
		}
		l.Filament = Filament{From: from, To: to, Remaining: TravelBeats}
		return true
	}
	return false
}

// SeaEnergy accounts for payments that have left a heart but have yet
// to appear as new armour. A live strand has no separate health pool.
func (v *Invasion) SeaEnergy() int {
	units := 0
	for _, l := range v.sea.lanes {
		if l.Remaining > 0 {
			units += Armor
		}
	}
	return units
}

func (v *Invasion) Filaments() []Filament {
	var out []Filament
	for _, l := range v.sea.lanes {
		if l.From != 0 {
			out = append(out, l.Filament)
		}
	}
	return out
}
