package organism

import "math"

// A colony's family and location are irrelevant to circulation. A wound
// creates demand, not a cut. A surviving body and three live inner links
// are the physical counterplay: a severed heart cannot live on remote aid.
func (v *Invasion) redirectIncome(groups []*basin) {
	if v.motion == nil || len(groups) < 2 || v.Power <= 0 || v.Paused() || v.event == nil ||
		v.event.settings.Contain || v.event.response == Braking {
		return
	}

	const (
		repair = iota
		establish
		reproduce
		priorities
	)
	var demand [priorities]float64
	var offered float64
	var donor *Heart
	for _, g := range groups {
		h, c := g.heart, g.colony
		g.shift = 0
		if c == nil || h.Reserve <= 0 || g.body == 0 || g.links < 3 || v.inTransit(h) {
			continue
		}
		reserve := v.growthReserve(h)
		hurt := v.Beat-h.Wounded <= quietBeats || len(g.injured) > 0
		charging := h.Nest != 0 || v.motion.Charge == h.Tile || g.saving
		// Protect an unfinished brood, promised armour, and the last
		// recovery reserve of a single surviving heart.
		rich := h.Reserve > 3*h.Capacity()/4
		if h.Mature && !hurt && !charging && g.pledge == 0 && g.links == 6 &&
			h.Reserve >= reserve && (!c.rebuilding() || rich) && len(g.buds) == 0 {
			// Ordinary donors share fresh income from the start. At level
			// four they can redirect more, and draw on their stored surplus.
			trained := v.canUse(h, aidLevel)
			g.shift = -.5 * g.income
			if trained {
				g.shift = -.75 * g.income
			}
			offered -= g.shift
			if trained && rich && (donor == nil || h.Reserve > donor.Reserve || h.Reserve == donor.Reserve && h.Tile < donor.Tile) {
				donor = h
			}
			continue
		}

		goal := min(h.Capacity(), reserve+3*Armor)
		switch {
		case hurt:
			g.priority = repair
		case charging:
			g.priority = reproduce
			goal = h.Capacity()
		case c.rebuilding() || h.Reserve < reserve:
			g.priority = establish
		default:
			continue
		}
		if v.defending() && g.priority != repair {
			continue
		}
		room := float64(goal-h.Reserve) - h.Credit
		g.shift = max(0, min(g.capacity, room)-g.income)
		demand[g.priority] += g.shift
	}

	// Spend each offer exactly once. Within a tier, share by unmet
	// capacity rather than map iteration order. Unused income stays home.
	var ratio [priorities]float64
	left := offered
	for i, need := range demand {
		if need > 0 {
			give := min(need, left)
			ratio[i] = give / need
			left -= give
		}
	}
	var recipient *basin
	for _, g := range groups {
		if g.shift < 0 && offered > 0 {
			g.income += g.shift * ((offered - left) / offered)
			continue
		}
		if g.shift <= 0 {
			continue
		}
		given := g.shift * ratio[g.priority]
		g.income += given
		g.heart.Aided = g.heart.Aided || given > 0
		if g.shift-given < 1 || g.priority == reproduce {
			continue
		}
		if recipient == nil || g.priority < recipient.priority ||
			g.priority == recipient.priority && poorer(g.heart, recipient.heart) {
			recipient = g
		}
	}
	// The stored component remains one unit for the entire world. Fresh
	// and stored support must fit the very same local collection limit.
	if v.canOccupy() && donor != nil && recipient != nil {
		donor.Reserve--
		recipient.heart.Reserve++
		recipient.heart.Aided = true
	}
}

func poorer(a, b *Heart) bool {
	aLevel, bLevel := float64(a.Reserve)+a.Credit, float64(b.Reserve)+b.Credit
	if math.Abs(aLevel-bLevel) < 1e-9 {
		return a.Tile < b.Tile
	}
	return aLevel < bLevel
}
