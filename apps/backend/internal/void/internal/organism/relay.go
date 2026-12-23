package organism

// The two closest-heart floods meet at a seam. Join their components
// there so the next cut takes effect before XP, with no second map walk.
func (g *basin) root() *basin {
	for g.parent != nil {
		if g.parent.parent != nil {
			g.parent = g.parent.parent
		}
		g = g.parent
	}
	return g
}

func (g *basin) connect(other *basin) {
	a, b := g.root(), other.root()
	if a == b {
		return
	}
	if a.heart.Tile > b.heart.Tile {
		a, b = b, a
	}
	b.parent = a
}

func (g *basin) territory() int { return len(g.cells) + g.balance }

func (g *basin) missing() int {
	target, _ := nextLevel(g.heart.Level)
	if target == 0 {
		target = nurserySize
	}
	return target - g.territory()
}

// A full landlocked heart can pay for a normal purchase at a connected
// front. Prefer the shortest distance to the next unlock, then tile ID.
// No extra income, no withdrawal below the cost of one purchase and no
// new claim without a real, defensible site. Spend after ordinary work.
func (v *Invasion) relayGrowth(groups []*basin) {
	if len(groups) < 2 || v.motion == nil || !v.canMigrate() || !v.canExpand() || v.Beat <= OpeningBeats+CounterBeats {
		return
	}
	ready := false
	for _, g := range groups {
		h := g.heart
		if len(g.edge) != 0 || !h.Mature || h.Reserve != h.Capacity() || g.missing() <= 0 ||
			v.Beat-h.Wounded <= quietBeats || g.guarding || g.pledge > 0 || g.saving || h.Nest != 0 || len(g.buds) > 0 ||
			len(g.injured) > 0 || v.motion.Charge == h.Tile || v.inTransit(h) {
			continue
		}
		root := g.root()
		if root.sponsor == nil || g.missing() < root.sponsor.missing() {
			root.sponsor = g
			ready = true
		}
	}
	if !ready {
		return
	}
	// Rotate over the stable heart order. Even with many full hearts the
	// entire world gets at most one such order per pulse.
	for offset := range len(groups) {
		front := groups[(v.Beat+offset)%len(groups)]
		h := front.heart
		if len(front.edge) == 0 || h.Reserve == 0 || front.guarding || front.bypass.first != 0 || v.inTransit(h) ||
			v.Beat-h.Wounded <= 2 {
			continue
		}
		donor := front.root().sponsor
		if donor == nil {
			continue
		}
		id := v.growthSite(front)
		if id == 0 {
			continue
		}
		payer := donor.heart
		payer.Reserve -= Armor
		v.enter(id, &Cell{HP: Armor, Hit: -2, Born: v.Beat, Source: h.Tile, Sponsor: payer.Tile}, payer)
		return
	}
}
