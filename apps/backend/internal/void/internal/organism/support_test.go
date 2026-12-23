package organism

import "testing"

func TestAdvanceAllowanceRespectsControlsAndLanding(t *testing.T) {
	v, _ := flightFixture(t)
	size := len(v.Cells)
	allow := func(price, room int) {
		t.Helper()
		if cost, left := v.Advances(); cost != price || left != room {
			t.Fatalf("got %d/%d, want %d/%d", cost, left, price, room)
		}
	}
	v.Beat = OpeningBeats
	allow(0, 0)
	v.Beat = OpeningBeats + CounterBeats
	allow(AdvanceCost, maxAdvances)
	v.event.settings.Paused = true
	allow(AdvanceCost, 0)
	v.event.settings.Paused = false
	v.event.settings.Contain = true
	allow(AdvanceCost, 0)
	v.event.settings.Contain = false
	v.event.response = Braking
	allow(AdvanceCost, 0)
	v.event.response = Steady
	v.motion.Flight.From = at(0, 0)
	v.event.windowLimit = size + v.seedSize() + 2
	allow(AdvanceCost, 2)
	v.event.windowLimit -= 2
	allow(AdvanceCost, 0)
	v.motion.Flight = Flight{}
	v.event.windowLimit = size + 1
	allow(AdvanceCost, 1)
	clear(v.Hearts)
	allow(AdvanceCost, 0)
}

func TestSupportOnlySuccessfulPlacementsAffectTheNextIncome(t *testing.T) {
	v, ground := flightFixture(t)
	v.Power = 3
	activity := v.Activity
	if v.ReplayAdvance(0) || v.ReplayAdvance(at(0, 0)) || v.ReplayAdvance(at(15, 0)) || v.event.support.Pending != 0 {
		t.Fatal("refused, already covered or disconnected click counted")
	}
	for i := range maxAdvances {
		id := at(12, -i)
		if !v.ReplayAdvance(id) {
			t.Fatal("failed replay", id)
		}
		if c := v.Cells[id]; c.HP != 1 || c.Born != v.Beat || c.Hit != v.Beat || c.Core != 0 {
			t.Fatal("a supporter installed more than one new layer", c)
		}
		if _, left := v.Advances(); left != maxAdvances-i-1 {
			t.Fatal(left)
		}
	}
	if v.Activity != activity || v.Regulation().Effective != 100 {
		t.Fatal("support was counted as ordinary player activity")
	}
	saved := v.Checkpoint()
	resumed, err := Restore(ground, 8000, saved)
	if err != nil {
		t.Fatal(err)
	}
	if _, left := resumed.Advances(); left != 0 {
		t.Fatal("restarting reset the cap")
	}
	resumed.beginBeat(len(resumed.Cells))
	if resumed.Regulation().Effective != 88 || resumed.event.support.Pending != 0 {
		t.Fatal("bad compensation", resumed.Regulation())
	}
	if _, left := resumed.Advances(); left != maxAdvances {
		t.Fatal("next pulse did not reset the cap")
	}
	resumed, err = Restore(ground, 8000, resumed.Checkpoint())
	if err != nil || resumed.Regulation().Effective != 88 {
		t.Fatal("restarting erased the active contribution", err)
	}
	for range 40 {
		resumed.beginBeat(len(resumed.Cells))
	}
	if resumed.Regulation().Effective != 100 || resumed.event.support.Rate != 0 {
		t.Fatal("idle supporters must not cost income")
	}
}

func TestSupportScalesWithActivityAndPreservesManualControls(t *testing.T) {
	for _, test := range []struct {
		rate       float64
		base, want int
	}{
		{0, 130, 130}, {.1, 100, 98}, {.2, 100, 95}, {1, 100, 88}, {25, 300, 264}, {1, MinStrength, MinStrength},
	} {
		s := support{Rate: test.rate}
		if got := s.adjust(test.base); got != test.want {
			t.Fatal(test, got)
		}
	}
}

func TestPlayerTileIsNotAWoundOrFreeArmour(t *testing.T) {
	v, ground := flightFixture(t)
	id := at(12, 0)
	if !v.ReplayAdvance(id) {
		t.Fatal("missing player tile")
	}
	resumed, err := Restore(ground, 8000, v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	resumed.Beat += 3
	groups, _ := resumed.partition()
	for _, g := range groups {
		for _, tile := range g.injured {
			if tile == id {
				t.Fatal("a supporter can drain the front by spamming repairs")
			}
		}
	}
	if resumed.Cells[id].HP != 1 || !resumed.Strike(id).Liberated {
		t.Fatal("a player advance should fall in one hit")
	}

	// A genuine lobe can be defended by the heart again.
	h := v.Hearts[at(9, 0)]
	lobe := at(10, 0)
	v.release(lobe)
	if !v.ReplayAdvance(lobe) {
		t.Fatal("could not restore lobe")
	}
	v.Beat += 3
	v.Power = 0
	groups, _ = v.partition()
	before := h.Reserve
	for _, g := range groups {
		if g.heart == h {
			v.tend(g)
		}
	}
	if v.Cells[lobe].HP != 2 || h.Reserve != before-1 {
		t.Fatal("lobe reinforcement was not paid", v.Cells[lobe], h.Reserve)
	}
}
