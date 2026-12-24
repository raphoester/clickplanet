package organism

import "slices"

// A single flood from all hearts assigns each connected cell to the nearest
// heart. A tie goes to the lower tile id. Detached cells receive no income.
type basin struct {
	heart   *Heart
	cells   []uint32
	edge    []uint32
	injured []uint32
	buds    []uint32
	body    int // connected tissue outside the core and its embryos
	links   int // live immediate neighbours supplied by this heart

	// Fresh income and the amount this heart could receive (+) or
	// redirect (-) this beat. Neither is stored across beats.
	income, shift float64
	colony        *colony

	// Physical connectivity is independent of family or landing site.
	parent    *basin
	land      territory // totals live on the root after the supply flood
	lastDonor uint32    // prefer a steady connection while both hearts are healthy

	// Recomputed each beat. These never prevent a repair or spend money.
	freshHit bool // core, lost tile or damaged tissue still waiting for repairs
	saving   bool
	pledge   int
	guarding bool
	bypass   bypass
}

type fragment struct {
	cells  []uint32
	oldest int
	sap    int
	bud    uint32
}

func (v *Invasion) partition() ([]*basin, []fragment) {
	queue := sorted(v.Hearts)
	groups := make([]*basin, 0, len(queue))
	owner := make(map[uint32]*basin, len(v.Cells))
	for _, id := range queue {
		h := v.Hearts[id]
		g := &basin{heart: h, freshHit: v.restingCut(h.Wounded)}
		owner[id] = g
		groups = append(groups, g)
	}
	for i := 0; i < len(queue); i++ {
		id := queue[i]
		g := owner[id]
		c := v.Cells[id]
		h := g.heart
		if c.Sap > 0 {
			v.recall(h)
			h.Reserve = min(h.Capacity(), h.Reserve+c.Sap)
		}
		c.Source, c.Isolated, c.Sap = h.Tile, 0, 0
		if c.Core != h.Tile {
			c.Core = 0
		}
		g.cells = append(g.cells, id)
		if v.motion != nil && v.Beat-c.Born >= oldGround {
			g.land.old++
		}
		if c.Core != 0 {
			c.Thin = false
		}
		if id != h.Tile && c.HP < Armor && !c.Thin {
			g.injured = append(g.injured, id)
			g.freshHit = g.freshHit || v.restingCut(c.Hit)
		}
		if c.Investment > 0 {
			g.buds = append(g.buds, id)
		} else if c.Core == 0 {
			g.body++
		}
		edge := false
		for _, n := range v.connected(id) {
			if v.Cells[n] == nil {
				edge = true
			} else if other := owner[n]; other == nil {
				owner[n] = g
				queue = append(queue, n)
			} else if other != g {
				g.connect(other)
			}
		}
		if edge {
			g.edge = append(g.edge, id)
		}
	}
	if v.motion != nil {
		for _, g := range groups {
			root := g.root()
			root.land.hearts++
			root.land.tiles += len(g.cells)
			if g != root {
				root.land.old += g.land.old
			}
		}
	}
	if len(queue) == len(v.Cells) {
		return groups, nil
	}
	var orphans []fragment
	for _, start := range sorted(v.Cells) {
		if _, ok := owner[start]; ok {
			continue
		}
		f := fragment{cells: []uint32{start}, oldest: v.Beat}
		owner[start] = nil
		for i := 0; i < len(f.cells); i++ {
			id := f.cells[i]
			c := v.Cells[id]
			if c.Isolated == 0 {
				// The energy stranded in a fresh cut comes out of the donor's
				// reserve once. Splitting a dying piece cannot mint more energy.
				if h := v.Hearts[c.Source]; h != nil {
					v.recall(h)
					c.Sap = min(Armor, max(0, h.Reserve-h.emergency()), max(0, 9-f.sap))
					h.Reserve -= c.Sap
				}
				c.Isolated = v.Beat
			}
			c.Core, c.Source = 0, 0
			f.sap += c.Sap
			f.oldest = min(f.oldest, c.Isolated)
			if c.Investment > 0 && (f.bud == 0 || c.Investment > v.Cells[f.bud].Investment) {
				f.bud = id
			}
			for _, n := range v.connected(id) {
				if _, ok := owner[n]; !ok && v.Cells[n] != nil {
					owner[n] = nil
					f.cells = append(f.cells, n)
				}
			}
		}
		orphans = append(orphans, f)
	}
	return groups, orphans
}

// Search the actual gap, from every living tip of the severed piece. A hit
// never makes a detour cheaper than the direct path. The path includes both ends.
func (v *Invasion) bridge(cells []uint32) []uint32 {
	if len(v.Hearts) == 0 {
		return nil
	}
	parents := make(map[uint32]uint32, len(cells))
	queue := slices.Clone(cells)
	for _, id := range queue {
		parents[id] = 0
	}
	start := 0
	for level := 0; level <= MaxBridge && start < len(queue); level++ {
		end := len(queue)
		for _, id := range queue[start:end] {
			for _, n := range v.ground.Neighbours(id) {
				if _, ok := parents[n]; ok {
					continue
				}
				if c := v.Cells[n]; c != nil {
					if c.Isolated != 0 || c.Source == 0 {
						continue
					}
					path := []uint32{n}
					for t := id; t != 0; t = parents[t] {
						path = append(path, t)
					}
					return path
				}
				if level < MaxBridge && v.site(n) != Protected {
					parents[n] = id
					queue = append(queue, n)
				}
			}
		}
		start = end
	}
	return nil
}

func (v *Invasion) spend(f *fragment, amount int) {
	f.sap -= amount
	for _, id := range f.cells {
		c := v.Cells[id]
		used := min(amount, c.Sap)
		c.Sap -= used
		amount -= used
		if amount == 0 {
			return
		}
	}
}

func (v *Invasion) justCut(id uint32) bool {
	at, cut := v.Freed[id]
	return cut && v.restingCut(at)
}

// A severed fragment can rebuild its cord immediately, but it cannot
// cover a heart through the same lobe that was just cut.
func (v *Invasion) freshLobeCut(id uint32) bool {
	if v.justCut(id) {
		for _, near := range v.ground.Neighbours(id) {
			if v.Hearts[near] != nil {
				return true
			}
		}
	}
	return false
}

func (v *Invasion) survive(f fragment) {
	if f.bud != 0 {
		c := v.Cells[f.bud]
		if Gestation-c.Investment <= f.sap {
			cost := min(Gestation-c.Investment, 3)
			v.spend(&f, cost)
			v.incubate(f.bud, cost)
			// A viable embryo commits the fragment's remaining sap. Spending
			// it on a second rescue could strand a half-finished birth.
			return
		}
	}
	if v.Beat-f.oldest >= Necrosis {
		for _, id := range f.cells {
			v.release(id)
		}
		return
	}
	path := v.bridge(f.cells)
	if len(path) < 3 {
		v.rescueBySea(&f)
		return
	}
	h := v.Hearts[v.Cells[path[0]].Source]
	if h == nil || v.inTransit(h) {
		return
	}
	left, right := 1, len(path)-2
	added := 0
	for added < 3 && left <= right && v.canOccupy() && (f.sap >= Armor || h.spendable() >= Armor) {
		fromFragment := f.sap >= Armor && (added%2 == 1 || h.spendable() < Armor)
		target := path[left]
		if fromFragment {
			target = path[right]
		}
		if v.freshLobeCut(target) {
			return
		}
		cell := &Cell{HP: Armor, Born: v.Beat, Hit: -2}
		if fromFragment {
			v.spend(&f, Armor)
			cell.Isolated = f.oldest
			right--
		} else {
			h.Reserve -= Armor
			cell.Source = h.Tile
			left++
		}
		if !v.enter(target, cell, h) {
			return
		}
		added++
	}
	// Thicken the point of contact with the same three-cell allowance. Every
	// strand paid for here comes with its two shields, including the first one.
	if left <= right || added == 0 {
		return
	}
	for _, t := range path[1 : len(path)-1] {
		for _, n := range v.ground.Neighbours(t) {
			if added >= 3 || h.Reserve == 0 || !v.canOccupy() {
				return
			}
			if v.Cells[n] != nil || v.freshLobeCut(n) || v.site(n) == Protected {
				continue
			}
			humanSide, tipSide := false, false
			for _, a := range v.ground.Neighbours(n) {
				c := v.Cells[a]
				if c == nil || c.Born == v.Beat {
					continue
				}
				if c.Isolated == 0 {
					humanSide = true
				} else {
					tipSide = true
				}
			}
			if !humanSide || !tipSide {
				continue
			}
			switch {
			case f.sap >= Armor:
				v.spend(&f, Armor)
			case h.spendable() >= Armor:
				h.Reserve -= Armor
			default:
				return
			}
			v.enter(n, &Cell{HP: Armor, Born: v.Beat, Hit: -2, Source: h.Tile}, h)
			added++
		}
	}
}
