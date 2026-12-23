package organism

// One beat's offers and available room. The living chain is rebuilt on
// every partition. Neither a cut nor a restart can bank unused aid.
type colonyAid struct {
	open            bool
	waiting         int
	offer, room     float64
	sent, received  float64
	donor, receiver *Heart
}

func (v *Invasion) redirectIncome(groups []*basin) {
	if v.motion == nil || len(v.motion.order) < 2 || !v.canMigrate() {
		return
	}
	for _, g := range groups {
		c, h := g.colony, g.heart
		g.shift = 0
		if c == nil || g.body == 0 || g.links != 6 || v.Beat-h.Wounded <= quietBeats {
			continue
		}
		a := &c.aid
		a.open = !c.pressured
		reserve := v.growthReserve(h)
		rich := h.Reserve > 3*h.Capacity()/4
		if c.next != nil && h.Mature && h.Reserve >= reserve && (!c.rebuilding() || rich) &&
			len(g.injured) == 0 && len(g.buds) == 0 {
			// A donor always keeps at least a quarter of its own income.
			g.shift = -.75 * g.income
			a.offer -= g.shift
			if rich && (a.donor == nil || h.Reserve > a.donor.Reserve) {
				a.donor = h
			}
			continue
		}
		if !a.open || c.Arrived == 0 {
			continue
		}
		// Stop at one normal beat's spending above the local reserve.
		space := float64(min(h.Capacity(), reserve+3*Armor)-h.Reserve) - h.Credit
		g.shift = max(0, min(g.capacity, space)-g.income)
		a.room += g.shift
	}
	v.motion.shareIncome()
	for _, g := range groups {
		if g.shift == 0 {
			continue
		}
		c, h := g.colony, g.heart
		a := &c.aid
		if g.shift < 0 {
			g.income += g.shift * (a.sent / a.offer)
			continue
		}
		received := g.shift * (a.received / a.room)
		g.income += received
		if g.shift-received >= 1 && c.rebuilding() &&
			(a.receiver == nil || h.Reserve < a.receiver.Reserve) {
			a.receiver = h
		}
	}
	if v.canOccupy() {
		v.motion.sendSurplus()
	}
}

// Up to a quarter of each donor's income can help older children recover.
// The other half travels on to the newest reachable colony. Only charge
// what was actually used, starting with the closest living parent.
func (m *migration) shareIncome() {
	// Divide the local share among all reachable rebuilding colonies.
	// The first child in a long chain must not consume the entire share.
	for i := len(m.order) - 1; i >= 0; i-- {
		c := m.order[i]
		if c.next != nil && c.next.aid.open {
			c.aid.waiting = c.next.aid.waiting
			if c.aid.room > 0 {
				c.aid.waiting++
			}
		}
	}
	var available, local float64
	for _, c := range m.order {
		a := &c.aid
		if !a.open {
			available, local = 0, 0
		}
		if c.next == nil || !c.next.aid.open {
			a.received = min(a.room, available)
			available, local = 0, 0
			continue
		}
		if a.waiting > 0 {
			a.received = min(a.room, local/float64(a.waiting))
		}
		available += a.offer - a.received
		local += a.offer/3 - a.received
	}
	var need float64
	for i := len(m.order) - 1; i >= 0; i-- {
		c := m.order[i]
		if c.next == nil || !c.next.aid.open {
			need = 0
		}
		a := &c.aid
		a.sent = min(need, a.offer)
		need += a.received - a.sent
	}
}

// A very full heart can spend a single stored unit on a growing child.
// One unit for the entire world, never one per donor or per generation.
func (m *migration) sendSurplus() {
	var richest, from, to *Heart
	for _, c := range m.order {
		a := &c.aid
		if !a.open {
			richest = nil
		}
		if h := a.receiver; richest != nil && h != nil && (to == nil || h.Reserve < to.Reserve) {
			from, to = richest, h
		}
		if h := a.donor; h != nil && (richest == nil || h.Reserve > richest.Reserve) {
			richest = h
		}
		if c.next == nil {
			richest = nil
		}
	}
	if to != nil {
		from.Reserve--
		to.Reserve++
	}
}
