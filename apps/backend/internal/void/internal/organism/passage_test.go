package organism

import (
	"slices"
	"testing"
)

// Split the field into two actual land components. The same row on
// opposite banks is close on screen but never a terrestrial neighbour.
func banks(t *testing.T, width int, reverse bool) (*field, *Invasion, uint32) {
	t.Helper()
	f := hexes()
	for r := -18; r <= 18; r++ {
		water := at(0, r)
		for _, n := range f.links[water] {
			f.links[n] = slices.DeleteFunc(f.links[n], func(other uint32) bool { return other == water })
		}
		delete(f.links, water)
	}
	s := make(Passage, width)
	for i := range s {
		r := i - width/2
		s[i] = [2]uint32{at(-1, r), at(1, r)}
	}
	f.passages = []Passage{s}
	root := at(-5, 2)
	if reverse {
		root = at(5, -2)
	}
	v, err := StartMature(f, DefaultRules(), root)
	if err != nil {
		t.Fatal(err)
	}
	return f, v, root
}

func TestFilamentsCostOrdinarySurplusAndNeverMakeLandNeighbours(t *testing.T) {
	f, v, root := banks(t, 3, true)
	h := v.Hearts[root]
	h.Reserve = h.emergency() + 2*Armor
	n := len(v.Cells)
	v.Power = 1
	g, _ := v.partition()
	v.tend(g[0])
	v.dispatch()
	tips := v.Filaments()
	if len(tips) != 2 || h.Reserve != h.emergency() || v.SeaEnergy() != 2*Armor || len(v.Cells) != n {
		t.Fatal(tips, h.Reserve, len(v.Cells))
	}
	for _, l := range tips {
		if l.Remaining != Budding || v.Cells[l.To] != nil || !v.Exposed(l.From) || slices.Contains(v.connected(l.From), l.To) {
			t.Fatal("immature strand carried supply", l)
		}
	}
	// A loss during preparation counts only once, and cannot move
	// the departure target away from the remaining paid buds.
	cut(t, v, tips[0].From)
	// The cut puts the sponsor on defence for two beats. Feed the
	// third purchase only after it can spend on sea growth again.
	v.Step(1)
	v.Step(1)
	h.Reserve += Armor
	v.Step(1)
	tips = v.Filaments()
	if len(tips) != 2 || tips[0].Remaining != tips[1].Remaining || tips[0].Remaining >= Budding {
		t.Fatal("a cut cancelled the rest of the batch", tips)
	}
	for range tips[0].Remaining {
		v.Step(3)
	}
	for _, l := range tips {
		if !slices.Contains(v.connected(l.To), l.From) || !slices.Contains(v.connected(l.From), l.To) ||
			slices.Contains(f.Neighbours(l.From), l.To) || !v.Exposed(l.To) || !v.Exposed(l.From) {
			t.Fatal("sea edges must only affect supply", l)
		}
	}
}

func TestSeaTipWaitsForActivityAndRoomThenHonoursProtection(t *testing.T) {
	f, v, root := banks(t, 3, false)
	v.Hearts[root].Reserve += Armor * 3
	v.Step(1)
	for range idleBeats {
		v.Step(0)
	}
	before := v.Filaments()
	for range 10 {
		v.Step(0)
	}
	if len(before) != 3 || !slices.Equal(v.Filaments(), before) {
		t.Fatal("unattended crossing", before, v.Filaments())
	}
	v.event = &event{settings: DefaultSettings()}
	v.event.startCombat(len(v.Cells), 1)
	s := Settings{Strength: 100, Contain: true}
	if err := v.Tune(s); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		v.Step(7)
	}
	if !slices.Equal(v.Filaments(), before) {
		t.Fatal("containment moved the wave")
	}
	s.Contain = false
	if err := v.Tune(s); err != nil {
		t.Fatal(err)
	}
	for range before[0].Remaining - 1 {
		v.Step(7)
	}
	f.blocked.Add(before[1].To)
	v.Step(7)
	if v.Cells[before[1].To] != nil || v.Cells[before[0].To] == nil || v.Cells[before[2].To] == nil ||
		len(v.Filaments()) != 2 || v.SeaEnergy() != 0 {
		t.Fatal("late shield cancelled the wrong tips", v.Filaments())
	}
	frame := v.View()
	frame.Filaments[0].From = 0
	if v.Filaments()[0].From == 0 {
		t.Fatal("published view aliases the organism")
	}
	v.End()
	if len(v.View().Filaments) != 0 || v.SeaEnergy() != 0 {
		t.Fatal("visible after stop")
	}
}

func TestLethalLandfallPrecedesIncomeAndSupply(t *testing.T) {
	f, v, root := banks(t, 1, false)
	v.ground = drainingGround{f}
	l := v.sea.lanes[0]
	l.Filament = Filament{From: at(-1, 0), To: at(1, 0), Remaining: 1}
	h := v.Hearts[root]
	h.Reserve = 1
	v.Step(200)
	if len(v.Hearts) != 0 || h.Reserve != 0 || len(v.Cells) != 0 || len(v.Filaments()) != 0 {
		t.Fatal("the trap must kill the sponsor before any income or supply", h)
	}
}

func TestLandingRespectsTheLastSlotOfTheRollingWindow(t *testing.T) {
	_, v, root := banks(t, 3, false)
	v.Hearts[root].Reserve += Armor * 3
	v.Step(1)
	for range ChargeBeats + TravelBeats - 1 {
		v.Step(1)
	}
	v.event = &event{windowLimit: len(v.Cells) + 1}
	before := len(v.Cells)
	if !v.advanceSea() || len(v.Cells) != before+1 || v.SeaEnergy() != Armor*2 {
		t.Fatal(v.Filaments())
	}
	if v.advanceSea() {
		t.Fatal("exceeded rolling allowance")
	}
	v.event.windowLimit += 2
	if !v.advanceSea() || v.SeaEnergy() != 0 || len(v.Cells) != before+3 {
		t.Fatal("paid tips did not resume")
	}
}

func TestRescueCanArriveOnTheLastBeatButCannotStartTooLate(t *testing.T) {
	for _, late := range []bool{false, true} {
		_, v, root := banks(t, 1, false)
		v.Hearts[root].Reserve += Armor
		for range 1 + ChargeBeats + TravelBeats {
			v.Step(1)
		}
		l := v.Filaments()[0]
		cut(t, v, l.From)
		v.event = &event{settings: DefaultSettings()}
		v.event.startCombat(len(v.Cells), 1)
		s := Settings{Strength: 100, Contain: true}
		if err := v.Tune(s); err != nil {
			t.Fatal(err)
		}
		// The first beat marks isolation. Wait until the next opportunity
		// is just early enough, then repeat one beat later.
		for range Necrosis - TravelBeats {
			v.Step(1)
		}
		if late {
			v.Step(1)
		}
		s.Contain = false
		if err := v.Tune(s); err != nil {
			t.Fatal(err)
		}
		v.Step(1)
		if late {
			// Ordinary land growth can still fill the old departure site.
			if len(v.Filaments()) != 0 || v.Cells[l.To].Isolated == 0 {
				t.Fatal("bought an impossible rescue")
			}
			continue
		}
		if len(v.Filaments()) != 1 {
			t.Fatal("skipped last viable rescue")
		}
		for range TravelBeats {
			v.Step(1)
		}
		if c := v.Cells[l.To]; c == nil || c.Isolated != 0 || c.Source != root {
			t.Fatal("necrosis won a tie with reconnection", c)
		}
	}
}

func TestSingleIslandAndOrphanCannotStartASecondClock(t *testing.T) {
	f, v, root := banks(t, 1, false)
	v.Hearts[root].Reserve += Armor
	v.Step(1)
	l := v.Filaments()[0]
	for _, id := range v.ground.Neighbours(l.From) {
		v.release(id)
		f.blocked.Add(id)
	}
	for range ChargeBeats + TravelBeats {
		v.Step(1)
	}
	near, far := v.Cells[l.From], v.Cells[l.To]
	if near == nil || far == nil || near.Isolated == 0 || far.Isolated != near.Isolated || far.Source != 0 {
		t.Fatal("arrival reset a stranded fragment's lifetime", near, far)
	}
	for range Necrosis {
		v.Step(1)
	}
	if v.Cells[l.From] != nil || v.Cells[l.To] != nil || len(v.Filaments()) != 0 || v.Hearts[root] == nil {
		t.Fatal("disconnected island outlived its supply")
	}
}
