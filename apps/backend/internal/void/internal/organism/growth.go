package organism

import (
	"math"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	shieldsPerBeat  = 13
	matureSize      = 37        // three rings around a centre
	supplyPrecision = 1_000_000 // millionths of a unit, rounded once per beat
	// Two five-ring territories (91 hexes each) can support a parent
	// and a growing child. Sizes are local to the supplying heart.
	nurserySize = 2 * 91
)

func (v *Invasion) defending() bool {
	return v.event != nil && v.event.response == Defending
}

func (v *Invasion) defendingCore(h *Heart) bool {
	return v.Beat-h.Wounded <= 2 && v.Beat-v.Cells[h.Tile].Hit <= 2
}

// A world birth needs a quiet core and a sheltered site. Losing distant
// skin requests help without resetting the clock of the entire basin.
func (v *Invasion) readyToBreed(h *Heart) bool {
	last := h.Wounded
	if v.motion != nil {
		last = v.Cells[h.Tile].Hit
	}
	return v.Beat-last > quietBeats
}

// A power cut must not suddenly release savings for land or sea expansion.
// Repairs, support and gestation can still draw on this buffer.
func (v *Invasion) growthReserve(h *Heart) int {
	if v.conserving(h) {
		return 2 * matureReserve
	}
	e := v.event
	if v.motion != nil || !h.Mature || e == nil || !e.outbreak() || !e.settings.Automatic {
		return h.emergency()
	}
	return 2 * matureReserve
}

// A large, threatened basin can lose its only heart before its replacement
// finishes. Pay for the most advanced connected bud from the parent's own
// energy before the path is cut. Detached buds still rely on trapped sap.
func (v *Invasion) finishBud(g *basin, threatened bool) bool {
	h, e := g.heart, v.event
	if !h.Mature || e == nil || !e.outbreak() || !e.settings.Automatic ||
		len(g.buds) == 0 || g.body < matureSize || (!threatened && h.Reserve > h.emergency()+Armor) {
		return false
	}
	id := g.buds[0]
	for _, other := range g.buds[1:] {
		if v.Cells[other].Investment > v.Cells[id].Investment {
			id = other
		}
	}
	paid := v.Cells[id].Investment
	if paid < 2*Gestation/3 {
		return false
	}
	spend := min(3, Gestation-paid, h.spendable())
	if spend == 0 {
		return false
	}
	h.Reserve -= spend
	v.incubate(id, spend)
	return true
}

// During an automatic defence, mature hearts reclaim one energy per
// shield from their own connected tissue. The flood is nearest-first,
// so work backwards to leave the core and its supply routes intact.
// At least one hit remains on every tile. No territory changes hands.
func (v *Invasion) contract(groups []*basin) {
	// Power never changes how many shields existing tissue can give up.
	active := v.defending() && v.Power > 0
	for _, g := range groups {
		h := g.heart
		h.Contracting = false
		if !active || !h.Mature || v.motion != nil && !v.readyToBreed(h) {
			continue
		}
		left := min(shieldsPerBeat, h.Capacity()-h.Reserve)
		for i := len(g.cells) - 1; i >= 0 && left > 0; i-- {
			c := v.Cells[g.cells[i]]
			if c.Core != 0 || c.Investment > 0 || c.Born == v.Beat || c.HP <= 1 {
				continue
			}
			draw := min(left, c.HP-1)
			c.HP -= draw
			h.Reserve += draw
			h.Contracting = true
			left -= draw
		}
	}
}

func (v *Invasion) tend(g *basin) {
	h := g.heart
	// Only a hit to the heart or its lobes warrants a local contraction.
	// An outer loss can request support without hoarding rescue energy.
	threatened := v.Beat-h.Wounded <= 2
	defensive := v.defending() || v.defendingCore(h)
	// The flood lists the heart and its immediate supply first. At equal
	// distance the core and the unborn heart get care before the outer skin.
	support := min(4, h.spendable())
	for _, vital := range []bool{true, false} {
		for _, id := range g.injured {
			c := v.Cells[id]
			if (c.Core != 0 || c.Investment > 0) != vital || support == 0 || v.restingCut(c.Hit) {
				continue
			}
			if !vital && (defensive || h.Reserve <= h.Capacity()/6) {
				continue
			}
			support--
			h.Reserve--
			c.HP++
		}
	}
	if v.Power == 0 {
		return
	}
	if v.finishDispersal(g) {
		return
	}
	committed := v.finishBud(g, threatened)
	if v.closeBreach(h) || committed || defensive || g.guarding {
		return
	}
	// During the first 20 combat pulses, players can take land and kill
	// hearts. Repairs and rescue still run, but no egg, bud or outward push
	// can consume the starting reserve. This is independent of Auto.
	if v.event != nil && v.event.outbreak() && v.Beat <= OpeningBeats+CounterBeats {
		return
	}
	if !h.Mature && len(g.cells) >= matureSize && !threatened && v.fullRing(h.Tile) {
		h.Mature = true
		v.markCore(h)
	}
	if r := g.bypass; r.first != 0 {
		if v.fortify(h, r.first) && r.second != 0 {
			v.fortify(h, r.second)
		}
		return
	}
	// Resume an existing investment before starting a new one.
	if len(g.buds) > 0 {
		id := g.buds[0]
		due := Gestation - v.Cells[id].Investment
		interrupted := threatened
		if v.motion != nil {
			interrupted = v.defendingCore(h) || v.Beat-v.Cells[id].Hit <= 2
		}
		if !interrupted || due <= 3 {
			rate := 2
			if v.motion != nil {
				rate = 4
			}
			spend := min(rate, due, max(0, h.Reserve-h.emergency()))
			h.Reserve -= spend
			v.incubate(id, spend)
		}
		if v.motion != nil {
			return
		}
	} else if h.Mature && v.canUse(h, broodLevel) && v.readyToBreed(h) && h.Reserve >= h.emergency()+Armor {
		if id := v.broodSite(g); id != 0 {
			h.Nest = 0
			h.Reserve--
			v.incubate(id, 1)
			if v.motion != nil {
				return
			}
		}
	}
	// A heart that keeps buying tiles at its normal floor can never
	// fill. Protect the planned birth only after emergency work.
	if g.saving || g.pledge > 0 || h.Nest != 0 || v.motion != nil && v.motion.Charge == h.Tile {
		return
	}
	if threatened && len(g.injured) > 0 {
		return
	}
	reserve := v.growthReserve(h)
	// A landing can be all core and have zero income. In a raid, let a
	// healthy neighbour buy just its first tile below the landing buffer.
	if g.body == 0 && h.Reserve < reserve+Armor && v.reliefFlank(g) {
		reserve = max(matureReserve, h.Reserve-Armor)
	}
	// Leave room for the circulation budget to send surplus to another
	// front. A stalled front cannot keep the local heart saving forever.
	if g.root().land.exporting && h.Mature && len(g.cells) >= broodSize && !threatened {
		reserve += frontierBudget
	}
	// Only a small outpost can sprint towards its first pair. A loss
	// during a migration cannot discount expansion across the world.
	cost := Armor
	if len(g.cells) < broodSize && v.dispersing() && !v.settling() && v.Beat-h.Wounded > quietBeats && v.motion.awayFromLoss(h.Tile) {
		cost = 1
	}
	for n := v.arm(g); n < 3 && h.Reserve >= reserve+cost && v.canExpand(); n++ {
		id := v.growthSite(g)
		if id == 0 {
			break
		}
		id, source := v.steer(g, id)
		price := cost
		if price < Armor && (v.motion.ground.LandingSite(id) == Protected || v.motion.pressure(id, nearBattle) > 0) {
			price = Armor
		}
		if h.Reserve < reserve+price {
			break
		}
		h.Reserve -= price
		if v.enter(id, &Cell{HP: price, Thin: price < Armor, Hit: -2, Born: v.Beat, Source: source}, h) {
			if price == Armor && !g.freshHit && !threatened {
				g.root().land.grew = true
			}
			if source == h.Tile {
				g.edge = append(g.edge, id)
			}
		}
	}
}

// Sustained attacks must be able to keep a breach open across pulses.
func (v *Invasion) restingCut(hit int) bool {
	if v.motion != nil {
		return v.Beat-hit <= 4
	}
	return v.Beat-hit <= 1
}

// A pierced ventricle diverts expansion back to the shortest open breach.
func (v *Invasion) closeBreach(h *Heart) bool {
	if v.Beat-h.Wounded > 8 {
		return false
	}
	wound := false
	tiles := h.Radius()
	if v.motion != nil {
		tiles = 1
	}
	mend := func(from, id uint32) {
		if v.Cells[id] != nil {
			return
		}
		at, cut := v.Freed[id]
		if !cut || v.site(id) == Protected {
			return
		}
		wound = true
		if tiles == 0 || h.spendable() < Armor || v.restingCut(at) || !v.canOccupy() {
			return
		}
		if source := v.Cells[from]; source == nil || source.Source != h.Tile || source.Born == v.Beat {
			return
		}
		h.Reserve -= Armor
		tiles--
		v.enter(id, &Cell{HP: Armor, Core: h.Tile, Source: h.Tile, Born: v.Beat, Hit: -2}, h)
	}
	for _, near := range v.ground.Neighbours(h.Tile) {
		mend(h.Tile, near)
	}
	if h.Mature {
		for _, near := range v.ground.Neighbours(h.Tile) {
			for _, far := range v.ground.Neighbours(near) {
				mend(near, far)
			}
		}
	}
	return wound
}

func (v *Invasion) fullRing(id uint32) bool {
	if len(v.ground.Neighbours(id)) < 6 {
		return false
	}
	for _, a := range v.ground.Neighbours(id) {
		if len(v.ground.Neighbours(a)) < 6 {
			return false
		}
		for _, b := range v.ground.Neighbours(a) {
			if c := v.Cells[b]; c == nil || c.Source != id || c.Investment > 0 {
				return false
			}
		}
	}
	return true
}

func (v *Invasion) markCore(h *Heart) {
	mark := func(id uint32) {
		if c := v.Cells[id]; c != nil && c.Investment == 0 && (c.Core == 0 || c.Core == h.Tile) {
			c.Core = h.Tile
			c.Source = h.Tile
			c.Isolated = 0
		}
	}
	mark(h.Tile)
	for _, t := range v.ground.Neighbours(h.Tile) {
		mark(t)
		if h.Mature {
			for _, u := range v.ground.Neighbours(t) {
				mark(u)
			}
		}
	}
}

func (v *Invasion) incubate(id uint32, units int) {
	c := v.Cells[id]
	c.Investment += units
	if c.Investment < Gestation {
		return
	}
	c.Investment = 0
	energy := Gestation / 2
	if v.motion != nil {
		energy = Gestation
	}
	child := v.addHeart(id, energy)
	v.markCore(child)
	if v.motion == nil {
		return
	}
	if home := v.motion.colonies[child.Home]; home != nil {
		// Record the birth immediately. A strike between this beat and the
		// next partition can kill either heart but cannot undo the handover.
		home.Established = true
		if home.Shoot.tip() == id {
			home.Shoot = shoot{Leader: id, Behind: home.Shoot.Leader}
		}
	}
}

// Prefer three complete layers of land tissue. Within each depth keep the
// farthest eligible site, so siblings still spread out. On a narrow island
// two layers are preferable to one, and one is enough to keep reproducing.
func (v *Invasion) nursery(g *basin) uint32 {
	var best uint32
	depth := 0
	for i := len(g.cells) - 1; i >= 0; i-- {
		id := g.cells[i]
		if v.canIncubate(id, g.heart.Tile) {
			cover := v.nurseryCover(id)
			if cover == 3 {
				return id
			}
			if cover > depth {
				best, depth = id, cover
			}
		}
	}
	return best
}

func (v *Invasion) canIncubate(id, parent uint32) bool {
	c := v.Cells[id]
	if c == nil || c.Source != parent || c.Core != 0 || c.Investment > 0 || c.HP < Armor && !c.Thin || len(v.ground.Neighbours(id)) < 6 {
		return false
	}
	for _, n := range v.ground.Neighbours(id) {
		a := v.Cells[n]
		if a == nil || a.Source != parent || a.Core != 0 || a.Investment > 0 {
			return false
		}
	}
	return true
}

// The first ring has already passed the parent's ownership check. An
// exposed tile or a coastline in either of the next rings limits cover.
func (v *Invasion) nurseryCover(id uint32) int {
	depth := 3
	for _, near := range v.ground.Neighbours(id) {
		if v.edge(near) {
			return 1
		}
		if depth == 3 {
			for _, far := range v.ground.Neighbours(near) {
				if v.edge(far) {
					depth = 2
					break
				}
			}
		}
	}
	return depth
}

func (v *Invasion) growthSite(g *basin) uint32 {
	var selected uint32
	best := -1
	seafaring := v.canUse(g.heart, seaLevel)
	// A site needs two attachments that don't depend on a single cut.
	// A stable tie break avoids a bias to low tile ids on the globe.
	for _, id := range g.edge {
		if v.supply.unsupported.Contains(id) {
			continue
		}
		for _, t := range v.ground.Neighbours(id) {
			if v.Cells[t] != nil {
				continue
			}
			if _, fresh := v.Freed[t]; fresh {
				continue
			}
			support := v.landSupport(t)
			if support == 0 {
				continue
			}
			site := v.site(t)
			if site == Protected {
				continue
			}
			score := support * 100
			if seafaring {
				score += v.coastPriority(t)
			}
			if site == Vacant {
				score += 150
			}
			score += int((t*2654435761 + uint32(v.Beat)*2246822519) >> 26)
			if score > best {
				best, selected = score, t
			}
		}
	}
	return selected
}

// A terminal cape cannot support a longer land branch. A bare heart
// may always replace its first lobe. All other growth needs two anchors.
func (v *Invasion) landSupport(id uint32) int {
	near := v.ground.Neighbours(id)
	n := 0
	var last uint32
	for _, t := range near {
		if c := v.Cells[t]; c != nil && c.Isolated == 0 && !v.supply.unsupported.Contains(t) {
			n++
			last = t
		}
	}
	if n == 1 && len(near) != 1 && v.Hearts[last] == nil {
		return 0
	}
	return n
}

// The world shares up to 60% of the current income rate across
// transfers. Only the fractional remainder carries across beats.
// Multiplying the latest rate by the age of the event would reprice past
// activity whenever players speed up or slow down.
func (v *Invasion) nextSupplyLimit() int {
	const maxSupply = 6
	e := v.event
	if e == nil {
		return maxSupply
	}
	rate := min(maxSupply, v.Rules.Income(v.Power)*incomeMultiplier(e.strength())*0.60)
	budget := e.supplyRemainder + int(math.Round(rate*supplyPrecision))
	e.supplyRemainder = budget % supplyPrecision
	return budget / supplyPrecision
}

// After the opening, colonies share a single transfer budget. Short
// encounters and the opening counterattack still use physical routes.
func (v *Invasion) support(groups []*basin) {
	if len(groups) < 2 {
		return
	}
	limit := v.nextSupplyLimit()
	if limit == 0 {
		return
	}
	if v.motion != nil {
		v.circulate(groups, limit)
		return
	}
	busy := cpcolls.NewSet[uint32]()
	for _, g := range groups {
		h := g.heart
		if v.Beat-h.Wounded > 2 {
			continue
		}
		need := min(limit, 2*h.Capacity()/3-h.Reserve)
		for lane := 0; lane < 3 && need > 0; lane++ {
			path := v.donorPath(h.Tile, busy)
			if len(path) == 0 {
				break
			}
			donor := v.Hearts[path[0]]
			amount := min(need, 2, donor.Reserve-donor.emergency())
			donor.Reserve -= amount
			h.Reserve += amount
			h.AidFrom, h.Aid = donor.Tile, uint8(amount)
			need -= amount
			busy.Add(path[1 : len(path)-1]...)
			v.Transfers = append(v.Transfers, Transfer{Path: path, Energy: amount})
			if len(path) == 2 {
				break
			}
		}
	}
}

func (v *Invasion) donorPath(start uint32, busy *cpcolls.Set[uint32]) []uint32 {
	parent := map[uint32]uint32{start: 0}
	queue := []uint32{start}
	for at := 0; at < len(queue); at++ {
		for _, next := range v.connected(queue[at]) {
			if c := v.Cells[next]; c == nil || c.Isolated > 0 || busy.Contains(next) {
				continue
			}
			if _, seen := parent[next]; seen {
				continue
			}
			parent[next] = queue[at]
			if h := v.Hearts[next]; h != nil && v.Beat-h.Wounded > 2 && h.Reserve > h.emergency() && !v.inTransit(h) {
				path := []uint32{}
				for t := next; t != 0; t = parent[t] {
					path = append(path, t)
				}
				return path
			}
			queue = append(queue, next)
		}
	}
	return nil
}

// Stable order is part of the simulator's reproducibility contract.
func (v *Invasion) Tiles() []uint32   { return sorted(v.Cells) }
func (v *Invasion) Centres() []uint32 { return sorted(v.Hearts) }

func (v *Invasion) Front() []uint32 {
	edge := make([]uint32, 0)
	for id := range v.Cells {
		if v.Exposed(id) {
			edge = append(edge, id)
		}
	}
	slices.Sort(edge)
	return edge
}
