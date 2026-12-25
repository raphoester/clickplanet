package organism

import (
	"cmp"
	"slices"
	"time"
)

const reliefRest = int(2 * time.Minute / Period)

// A loss at an outpost can move one existing core to the surviving
// flank. Only the pulse processing the casualty can order a transfer.
// The clock is global and independent of the next ten-heart division.
func (v *Invasion) reinforce(groups []*basin) bool {
	m := v.motion
	if m == nil || m.dispersal.Outpost == 0 || m.dispersal.At != v.Beat ||
		v.Beat < m.dispersal.ReliefAt || m.Flight.From != 0 || !v.canMigrate() || v.seedSize() == 0 {
		return false
	}
	outpost := m.colonies[m.dispersal.Outpost]
	if outpost == nil || outpost.hearts < 2 || outpost.hearts >= divisionHearts ||
		outpost.size >= divisionHearts*broodSize {
		return false
	}
	var allies []*basin
	var sources []*basin
	for _, g := range groups {
		root := g.root()
		if g.colony == outpost {
			if root.land.hearts >= 2 && root.land.hearts < divisionHearts &&
				len(g.edge) > 0 && !g.freshHit && v.readyToBreed(g.heart) && v.fullRing(g.heart.Tile) {
				allies = append(allies, g)
			}
			continue
		}
		// Leave at least one full group in the donor body. Never
		// withdraw from the same battle or from a new landing.
		if root.land.hearts > divisionHearts && root.land.tiles >= divisionHearts*broodSize &&
			!g.freshHit && g.heart.Reserve >= matureReserve+Armor &&
			m.awayFromLoss(g.heart.Tile) && !v.conserving(g.heart) {
			sources = append(sources, g)
		}
	}
	if len(allies) == 0 || len(sources) == 0 {
		return false
	}
	to, ok := v.reliefSite(allies)
	if !ok {
		return false
	}
	slices.SortFunc(sources, func(a, b *basin) int {
		return cmp.Or(b.root().land.tiles-a.root().land.tiles, b.heart.Reserve-a.heart.Reserve,
			cmp.Compare(a.heart.Tile, b.heart.Tile))
	})
	// Bound whole-body connectivity checks, even on a narrow peninsula.
	checks := 0
	for _, g := range sources {
		p, ok := v.parcel(g)
		if !ok {
			continue
		}
		root := g.root()
		for _, other := range groups {
			if other != g && other.root() == root {
				if v.canWithdraw([]parcel{p}, other.heart.Tile, root.land.tiles) {
					v.moveCore(p, outpost.Site, to)
					m.dispersal.ReliefAt = v.Beat + reliefRest
					return true
				}
				break
			}
		}
		checks++
		if checks == 3 {
			break
		}
	}
	return false
}

// A two-ring core can only touch the flank from three steps away.
// Prefer the side farthest from the casualty. Two distinct attachments
// to an intact ally are required, so no blocking a breach or reviving
// isolated tissue. All ordinary landing protections still apply.
func (v *Invasion) reliefSite(allies []*basin) ([compactSize]uint32, bool) {
	m := v.motion
	var edges []uint32
	flank := make(map[uint32]*basin)
	for _, g := range allies {
		for _, id := range g.edge {
			edges = append(edges, id)
			flank[id] = g.root()
		}
	}
	sites, distance := routes(v.ground, edges, 3)
	var best [compactSize]uint32
	nearest := 2.0
	for _, id := range sites {
		if distance[id].depth != 3 {
			continue
		}
		proximity := m.ground.Proximity(m.dispersal.Loss, id)
		if proximity >= nearest {
			continue
		}
		disk, ok := v.disk(id)
		if ok && v.touchesFlank(disk[:compactSize], flank) {
			best, nearest = [compactSize]uint32(disk[:]), proximity
		}
	}
	return best, best[0] != 0
}

func (v *Invasion) touchesFlank(tiles []uint32, flank map[uint32]*basin) bool {
	var first uint32
	wide := false
	for _, id := range tiles {
		if v.landingGround(id) == Protected {
			return false
		}
		for _, n := range v.ground.Neighbours(id) {
			if v.Cells[n] == nil {
				continue
			}
			if flank[n] == nil || first != 0 && flank[n] != flank[first] {
				return false
			}
			if first == 0 {
				first = n
			} else if first != n {
				wide = true
			}
		}
	}
	return wide
}
