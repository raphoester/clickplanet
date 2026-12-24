package organism

// The tip advances only inside a three-ring sleeve. A colony still earning
// its second heart steers all of its own ordinary purchases for six rows.
// Six separates a departing three-ring disk from its sibling's two-ring core.
// Established fronts steer three in ten purchases for eight rows per leg.
const (
	firstLeg  = 6
	fullLeg   = 8
	broodSize = 2*matureSize + 1
)

type shoot struct {
	Leader, Behind              uint32
	Path                        [fullLeg]uint32
	Length, Step, Share, Misses int
}

func (s *shoot) tip() uint32 {
	if s.Length == 0 {
		return 0
	}
	return s.Path[s.Length-1]
}

// Local nests are promises of a site, never a free embryo. Keep the
// selected centre while its three rings are supplied. Growing in a new
// direction cannot change a location players are already defending.
func (v *Invasion) planNurseries(groups []*basin) {
	if v.motion == nil {
		return
	}
	for _, g := range groups {
		h := g.heart
		if !h.Mature || !v.canUse(h, broodLevel) || len(g.buds) > 0 || v.motion.Charge == h.Tile || v.inTransit(h) {
			h.Nest = 0
			continue
		}
		required := nurserySize
		if g.colony.needsPair() {
			required = broodSize
		}
		if len(g.cells) < required {
			h.Nest = 0
			continue
		}
		if h.Nest != 0 && v.sheltered(h.Nest, h.Tile) {
			continue
		}
		h.Nest = 0
		if !v.canMigrate() || g.saving || g.pledge > 0 {
			continue
		}
		// Prefer the visible end of a broad shoot. Otherwise the reverse
		// supply flood gives the farthest safe tile in stable board order.
		if s := &g.colony.Shoot; s.Leader == h.Tile && s.tip() != 0 {
			if v.sheltered(s.tip(), h.Tile) {
				h.Nest = s.tip()
				continue
			}
			// Finish the planned sleeve before selecting a nearby fallback.
			if g.colony.needsPair() && s.Step < s.Length {
				continue
			}
		}
		for i := len(g.cells) - 1; i >= 0; i-- {
			if id := g.cells[i]; v.sheltered(id, h.Tile) {
				h.Nest = id
				break
			}
		}
	}
}

func (v *Invasion) sheltered(id, parent uint32) bool {
	if !v.canIncubate(id, parent) {
		return false
	}
	// Reject an exposed second or third ring before building a full disk.
	for _, n := range v.ground.Neighbours(id) {
		if v.edge(n) {
			return false
		}
	}
	row, ok := v.disk(id)
	if !ok {
		return false
	}
	for _, tile := range row {
		if c := v.Cells[tile]; c == nil || c.Source != parent || c.Isolated > 0 || c.Investment > 0 {
			return false
		}
	}
	return true
}

// A lone founder can establish a second heart at half energy. An
// established family saves a full tank before developing another bud.
func (c *colony) birthEnergy(h *Heart) int {
	if c.needsPair() {
		return h.Capacity() / 2
	}
	return h.Capacity()
}

func (v *Invasion) broodSite(g *basin) uint32 {
	if g.colony != nil {
		h := g.heart
		if h.Reserve >= g.colony.birthEnergy(h) && h.Nest != 0 && v.canMigrate() && v.sheltered(h.Nest, h.Tile) {
			return h.Nest
		}
		return 0
	}
	if len(g.cells) < nurserySize {
		return 0
	}
	return v.nursery(g)
}

// A bend is chosen once per leg, on the actual land graph. Prefer fresh
// ground ahead of the previous heart. A deterministic tie break makes the
// branch stable across saves without giving every outbreak the same course.
func (v *Invasion) aim(c *colony, leader uint32) bool {
	s := &c.Shoot
	length := fullLeg
	if c.needsPair() {
		length = firstLeg
	}
	sites, walk := routes(v.ground, []uint32{leader}, length)
	var goal uint32
	best := -1
	for _, id := range sites {
		if walk[id].depth != length || v.Cells[id] != nil || len(v.ground.Neighbours(id)) != 6 {
			continue
		}
		if _, freed := v.Freed[id]; freed {
			continue
		}
		open := 0
		for _, n := range v.ground.Neighbours(id) {
			if v.Cells[n] == nil && v.site(n) != Protected {
				open++
			}
		}
		score := open*100 + int((id*2654435761+uint32(v.Beat)*2246822519)>>26)
		// Prefer a quieter approach within this front (about 64 km).
		score -= 150 * v.motion.pressure(id, .99995)
		if s.Behind != 0 && v.motion.ground.Proximity(s.Behind, id) < v.motion.ground.Proximity(s.Behind, leader) {
			score += 200
		}
		if goal == 0 || score > best {
			best, goal = score, id
		}
	}
	if goal == 0 {
		return false
	}
	s.Leader = leader
	s.Length = length
	for i := length - 1; i >= 0; i-- {
		s.Path[i] = goal
		goal = walk[goal].parent
	}
	return true
}

// Feed only along a live route. No steering order can add a purchase,
// spend a defence reserve or pass through a cut. A stalled order falls
// back to the ordinary growth site on the same beat.
func (v *Invasion) steer(g *basin, normal uint32) (uint32, uint32) {
	c, h := g.colony, g.heart
	if c == nil || v.Beat-h.Wounded <= quietBeats {
		return normal, h.Tile
	}
	s := &c.Shoot
	if !c.needsPair() {
		s.Share += 3
		if s.Share < 10 {
			return normal, h.Tile
		}
		s.Share -= 10
	}
	if s.Leader == 0 || v.Hearts[s.Leader] == nil || v.Hearts[s.Leader].Home != h.Home {
		*s = shoot{}
		if !h.Mature {
			return normal, h.Tile
		}
		s.Leader = h.Tile
	}
	lead := v.Hearts[s.Leader]
	if !lead.Mature || v.Beat-lead.Wounded <= quietBeats || v.inTransit(lead) ||
		v.supply.nodes[v.supply.index[h.Tile]].root != v.supply.nodes[v.supply.index[lead.Tile]].root {
		return normal, h.Tile
	}
	if s.Length == 0 && !v.aim(c, s.Leader) {
		*s = shoot{}
		return normal, h.Tile
	}
	for s.Step < s.Length {
		// A retreat or a new choke point cancels this leg. No tissue
		// already bought disappears and no paid sap is refunded.
		if s.Step > 0 {
			at := s.Path[s.Step-1]
			if cell := v.Cells[at]; cell == nil || cell.Isolated > 0 || v.supply.unsupported.Contains(at) {
				*s = shoot{}
				break
			}
		}
		id, complete := v.nextRow(s.Path[s.Step], s.Leader)
		if complete {
			s.Step++
			continue
		}
		if id != 0 {
			s.Misses = 0
			return id, s.Leader
		}
		s.Misses++
		if s.Misses >= fullLeg {
			*s = shoot{}
		}
		break
	}
	return normal, h.Tile
}

func (v *Invasion) nextRow(centre, leader uint32) (uint32, bool) {
	row, ok := v.disk(centre)
	if !ok {
		return 0, false
	}
	best := 1
	var choice uint32
	complete := true
	for _, id := range row {
		if c := v.Cells[id]; c != nil {
			if c.Isolated > 0 || v.supply.unsupported.Contains(id) {
				return 0, false
			}
			continue
		}
		complete = false
		if _, fresh := v.Freed[id]; fresh || v.site(id) == Protected {
			continue
		}
		if support := v.landSupport(id); support > best {
			for _, near := range v.ground.Neighbours(id) {
				if n := v.Cells[near]; n != nil && n.Source == leader && !v.supply.unsupported.Contains(near) {
					best, choice = support, id
					break
				}
			}
		}
	}
	return choice, complete
}
