package organism

import "math"

// A lost heart leaves one short opportunity, never a queue of lives.
// Only tissue actually removed can pay for a bud. The parent still has
// to finish it on a later pulse, and the bud can be cut in the meantime.
const (
	broodPayment = 4
	reclaimed    = Gestation - broodPayment
	// A world may replace one heart per young heart's capacity in
	// income. Bound the wait even after a dip in activity.
	minimumRate = .25
)

// A travelling or newly planted heart already replaces a casualty.
// The network can still launch another spore and pay for normal births.
func (v *Invasion) settling() bool {
	m := v.motion
	return m != nil && (m.Flight.From != 0 || v.Beat < m.settleUntil)
}

// Fix the interval at landing so a burst or a quiet spell cannot move
// its end. Use the time to earn a landing and one adult reserve at the
// current rate, with a floor of one energy per beat. No second debit.
func (v *Invasion) settlementBeats(size int) int {
	cost := landingCost(size) + matureCapacity
	income := v.Rules.Income(v.Power) * incomeMultiplier(v.event.strength())
	return int(math.Ceil(float64(cost) / max(1, income)))
}

type dispersal struct {
	Loss     uint32
	At, Next int
	Pending  bool
}

func (d dispersal) valid(beat int, last uint32) bool {
	if d.Loss == 0 {
		return d == (dispersal{})
	}
	return d.Loss <= last && d.At > 0 && d.At <= beat && d.Next >= 0 && d.Next <= beat+youngCapacity/minimumRate
}

func (v *Invasion) dispersing() bool {
	m := v.motion
	return m != nil && m.dispersal.Loss != 0 && v.Beat-m.dispersal.At < activityBeats && v.canMigrate()
}

func (m *migration) awayFromLoss(id uint32) bool {
	return m.ground.Proximity(m.dispersal.Loss, id) <= nearBattle
}

// An outbreak can replace a casualty only with another adult, a quiet
// site and enough space for two hearts. The dead core never receives
// aid or moves out from under the players who were attacking it.
func (v *Invasion) disperse(groups []*basin) *basin {
	if !v.dispersing() || v.settling() {
		return nil
	}
	m := v.motion
	d := &m.dispersal
	if !d.Pending || v.Beat < d.Next {
		return nil
	}
	var parent *basin
	var site uint32
	quietest := activityBeats + 1
	for _, g := range groups {
		h := g.heart
		if !h.Mature || !v.canUse(h, broodLevel) || h.Reserve < matureReserve || v.Beat-h.Wounded <= quietBeats ||
			len(g.buds) > 0 || g.saving || g.pledge > 0 || m.Charge == h.Tile || v.inTransit(h) {
			continue
		}
		if len(g.cells) < broodSize || g.colony.size < (g.colony.hearts+1)*broodSize || !m.awayFromLoss(h.Tile) {
			continue
		}
		heat := m.pressure(h.Tile, nearBattle)
		if parent != nil && (heat > quietest || heat == quietest && !preferParent(g, parent)) {
			continue
		}
		if id := v.dispersalSite(g); id != 0 {
			parent, site, quietest = g, id, heat
		}
	}
	if parent == nil {
		return nil
	}
	parent.heart.Nest = 0
	v.incubate(site, reclaimed)
	d.Pending = false
	// This is a shared clock, independent of how many hearts survive.
	// A coordinated rush can outrun it.
	income := v.Rules.Income(v.Power) * incomeMultiplier(v.event.strength())
	d.Next = v.Beat + int(math.Ceil(youngCapacity/max(minimumRate, income)))
	return parent
}

func (v *Invasion) dispersalSite(g *basin) uint32 {
	h := g.heart
	// Honour a visible nest. Otherwise search from the far side of the
	// territory and leave at least two layers of tissue around the bud.
	if h.Nest != 0 {
		if v.sheltered(h.Nest, h.Tile) && v.motion.awayFromLoss(h.Nest) {
			return h.Nest
		}
		return 0
	}
	for i := len(g.cells) - 1; i >= 0; i-- {
		id := g.cells[i]
		if v.canIncubate(id, h.Tile) && v.nurseryCover(id) >= 2 && v.motion.awayFromLoss(id) {
			return id
		}
	}
	return 0
}

// Finish the last paid step ahead of optional road work. No accelerated
// healing, and a fresh hit to the heart or the bud still interrupts it.
func (v *Invasion) finishDispersal(g *basin) bool {
	if len(g.buds) == 0 || !v.dispersing() {
		return false
	}
	id := g.buds[0]
	h, c := g.heart, v.Cells[id]
	left := Gestation - c.Investment
	if left > broodPayment || v.Beat-h.Wounded <= 2 || v.Beat-c.Hit <= 2 || h.Reserve-left < matureReserve-broodPayment {
		return false
	}
	h.Reserve -= left
	v.incubate(id, left)
	return true
}

// At equal activity, favour an outpost and leave level five free to
// seed elsewhere. Otherwise favour the largest supplied territory.
func preferParent(a, b *basin) bool {
	if (a.colony.Arrived > 0) != (b.colony.Arrived > 0) {
		return a.colony.Arrived > 0
	}
	if (a.heart.Level == seedLevel) != (b.heart.Level == seedLevel) {
		return a.heart.Level != seedLevel
	}
	if len(a.cells) != len(b.cells) {
		return len(a.cells) > len(b.cells)
	}
	return a.heart.Reserve > b.heart.Reserve
}
