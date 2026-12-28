package organism

// The supply flood rebuilds these counters on every beat. A landing, a
// severed isthmus and a new bridge all change the next decision.
type territory struct {
	hearts, tiles, old int
	exporting, grew    bool
}

func (t territory) established() bool { return t.hearts >= 2 && t.tiles >= broodSize }

// Measure age inside each body. A surge of new tissue overseas cannot
// make a long occupation at home any younger.
func (t territory) stale(active bool) bool {
	return t.hearts >= 2*smallDivisionHearts && (10*t.old > 2*t.tiles || active && 10*t.old > t.tiles)
}

// A 50% share may be healthy with two solid fronts and excessive with
// ten. Use the tighter of the initial band and a multiple of the average
// share available to each solid front. Compare products to keep ties exact.
func (t territory) dominant(active bool, total, fronts int) bool {
	if active {
		return 10*t.tiles > 6*total || 2*fronts*t.tiles > 3*total
	}
	return 10*t.tiles > 7*total || fronts*t.tiles > 2*total
}

// Compare the footprint of living bodies, including during flight recovery.
// The two bands keep a single cut or capture from reversing the strategy.
func (v *Invasion) excessBody(groups []*basin) *basin {
	d := &v.motion.division
	var largest, oldest *basin
	var tiles, fronts int
	for _, root := range groups {
		if root.parent != nil {
			continue
		}
		tiles += root.land.tiles
		// A convoy arrives with bare cores and no collecting tissue.
		// Wait for enough land to support ten growing hearts.
		if root.land.hearts >= divisionHearts && root.land.tiles >= divisionHearts*broodSize {
			fronts++
		}
		if largest == nil || root.land.tiles > largest.land.tiles {
			largest = root
		}
		if root.land.stale(d.Stale) && (oldest == nil || root.land.old > oldest.land.old) {
			oldest = root
		}
	}
	if largest == nil {
		return nil
	}
	d.Dominant = largest.land.dominant(d.Dominant, tiles, fronts)
	d.Stale = oldest != nil
	if d.Dominant {
		return largest
	}
	return oldest
}

func (v *Invasion) balanceTerritory(groups []*basin) *basin {
	if v.motion == nil || !v.canMigrate() || v.seedSize() == 0 {
		return nil
	}
	source := v.excessBody(groups)
	if source == nil || source.land.hearts < 2*divisionHearts || len(v.Cells) < v.event.history[v.event.cursor] {
		return nil
	}
	for _, other := range groups {
		if other.parent == nil && other != source && other.land.established() {
			source.land.exporting = true
			return source
		}
	}
	return nil
}

// Trade at most one edge tile for a real, paid advance elsewhere. A failed
// landing, a shield hit or a promise to grow cannot pay for a withdrawal.
// No credit carries over from a front that has since been destroyed.
func (v *Invasion) withdraw(groups []*basin, source *basin) {
	// A birth can mask a heart killed by a trap in the same beat.
	// Either invalidates the supply survey used to choose a safe rim.
	if len(v.Cells) <= v.event.history[v.event.cursor] || len(v.fallen) != 0 || len(v.Hearts) != len(groups) {
		return
	}
	for _, root := range groups {
		if root != source && root.land.grew && root.land.established() {
			if id := v.oldRim(groups, source); id != 0 {
				v.release(id)
				v.motion.division.leave(id, v.Beat)
			}
			return
		}
	}
}

func (v *Invasion) oldRim(groups []*basin, source *basin) uint32 {
	var choice uint32
	latest := v.Beat - WindowBeats
	if !v.motion.division.Dominant {
		latest = v.Beat - oldGround
	}
	for _, g := range groups {
		h := g.heart
		if g.root() != source || len(g.cells) <= broodSize || g.freshHit || g.guarding ||
			g.saving || g.pledge > 0 || h.Nest != 0 || len(g.buds) > 0 ||
			v.Beat-h.Wounded <= quietBeats || v.inTransit(h) || v.motion.Charge == h.Tile {
			continue
		}
		for _, id := range g.edge {
			c := v.Cells[id]
			if c != nil && c.Born <= latest && v.safeRim(id) {
				choice, latest = id, c.Born-1
			}
		}
	}
	return choice
}

// The existing supply walk already tells us which tiles are cut vertices.
// Exclude neighbours added after that walk and never expose a core or bud.
func (v *Invasion) safeRim(id uint32) bool {
	c := v.Cells[id]
	if c.Core != 0 || c.Investment != 0 || c.Thin || c.HP != Armor || len(v.sea.anchors[id]) != 0 {
		return false
	}
	s := &v.supply
	i := s.index[id]
	if i == 0 || s.unsupported.Contains(id) {
		return false
	}
	edge := false
	for _, near := range v.ground.Neighbours(id) {
		c := v.Cells[near]
		if c == nil {
			edge = true
			continue
		}
		j := s.index[near]
		if c.Core != 0 || c.Investment != 0 || j == 0 || s.nodes[j].parent == i && s.nodes[j].low >= i {
			return false
		}
	}
	return edge
}
