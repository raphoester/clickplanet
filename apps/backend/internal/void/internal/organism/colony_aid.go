package organism

import (
	"cmp"
	"slices"
)

// An established frontier normally keeps enough for two purchases
// before becoming a donor.
const frontierBudget = 2 * Armor

// While a sibling is under fire, give intact outer cores a chance
// to grow collecting tissue. Never feed an isolated or breached heart.
func (v *Invasion) reliefFlank(g *basin) bool {
	c, h := g.colony, g.heart
	return c != nil && c.Arrived > 0 && c.underAttack(v.Beat) && c.hearts <= divisionHearts &&
		h.Mature && len(g.cells) < matureSize && len(g.edge) > 0 && g.root().land.hearts >= 2 &&
		!g.freshHit && len(g.injured) == 0 && v.Beat-h.Wounded > quietBeats &&
		v.canMigrate() && v.canExpand() && v.fullRing(h.Tile)
}

// Each gift is a real debit from one heart to another. The entire world
// shares one activity-scaled allowance. A growing colony can draw from
// across an ocean, but a breached core cannot use it to undo a raid.
func (v *Invasion) circulate(groups []*basin, budget int) {
	if budget <= 0 || !v.canMigrate() {
		return
	}
	type request struct {
		basin          *basin
		priority, need int
	}
	const (
		relief = iota
		establish
		landing
		departure
		birth
		pioneer
		frontier
	)
	var requests []request
	var donors []*basin
	for _, g := range groups {
		h := g.heart
		if g.colony == nil || g.pledge > 0 || h.Reserve <= 0 || v.inTransit(h) || !v.readyToBreed(h) {
			continue
		}
		reserve := v.growthReserve(h)
		priority, goal := frontier, reserve+frontierBudget
		switch {
		case v.reliefFlank(g):
			priority, goal = relief, reserve+Armor
			if g.body == 0 {
				goal = matureReserve + Armor
			}
		// A convoy arrives with only cores, so it has no tissue to earn
		// income. Fund the first normal purchase on an intact outer ring.
		// An isolated, wounded or stranded heart cannot claim this help.
		case g.body == 0 && v.conserving(h) && g.root().land.hearts >= 2 && len(g.edge) > 0 &&
			len(g.injured) == 0 && !g.freshHit && v.canExpand() && v.fullRing(h.Tile):
			priority, goal = landing, reserve+Armor
		case g.body == 0 || g.links < 3:
			continue
		case g.colony.needsPair() && h.Nest != 0:
			priority, goal = establish, g.colony.birthEnergy(h)
		case g.colony.needsPair() && h.Reserve < goal:
			priority = establish
		case v.motion.Charge == h.Tile || g.saving:
			priority, goal = departure, h.Capacity()
		case h.Nest != 0:
			priority, goal = birth, g.colony.birthEnergy(h)
		case g.colony.rebuilding() && h.Reserve < goal:
			priority = establish
		case g.colony.hearts == 2 && g.colony.Arrived > 0 && h.Level < seedLevel &&
			len(g.cells) < nurserySize && len(g.edge) > 0 && h.Reserve < goal:
			priority = pioneer
		case h.Mature && h.Reserve > goal && g.links == 6 && len(g.injured) == 0 &&
			len(g.buds) == 0 && v.Beat-h.Wounded > quietBeats:
			donors = append(donors, g)
			continue
		case g.root().land.exporting || len(g.edge) == 0 || v.Beat-h.Wounded <= quietBeats:
			continue
		}
		if need := min(h.Capacity(), goal) - h.Reserve; need > 0 {
			requests = append(requests, request{g, priority, need})
		}
	}
	if len(requests) == 0 || len(donors) == 0 {
		return
	}
	// A fixed order makes the same decisions after restoring a checkpoint.
	slices.SortFunc(requests, func(a, b request) int {
		// Finish one foothold before starting another.
		if (a.priority == landing || a.priority == relief) && a.priority == b.priority && a.need != b.need {
			return a.need - b.need
		}
		// Give one young pair room to raise a parent before spreading
		// the same limited surplus across every established frontier.
		if a.priority == pioneer && b.priority == pioneer && len(a.basin.cells) != len(b.basin.cells) {
			return len(b.basin.cells) - len(a.basin.cells)
		}
		return cmp.Or(a.priority-b.priority, b.need-a.need, cmp.Compare(a.basin.heart.Tile, b.basin.heart.Tile))
	})
	for _, r := range requests {
		if len(donors) == 0 || budget <= 0 {
			break
		}
		// Prefer a vein to a long jump. Keep the same visible connection
		// while there is surplus, then choose the fullest replacement.
		// There can be at most six such scans per beat.
		root := r.basin.root()
		index, best := 0, -1
		for i, d := range donors {
			score := d.heart.Reserve
			if d.heart.Tile == r.basin.lastDonor {
				score += matureCapacity
			}
			if d.root() == root {
				score += 2 * matureCapacity
			}
			if score > best {
				index, best = i, score
			}
		}
		d := donors[index]
		donors = slices.Delete(donors, index, index+1)
		donor, receiver := d.heart, r.basin.heart
		rate := 1
		if v.canUse(donor, aidLevel) {
			rate = 2
		}
		amount := min(rate, r.need, budget)
		donor.Reserve -= amount
		receiver.Reserve += amount
		receiver.AidFrom, receiver.Aid = donor.Tile, uint8(amount)
		receiver.RemoteAid = d.root() != root
		budget -= amount
	}
}
