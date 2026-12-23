package organism

import "testing"

func TestLocalDefenceSavesEnergyWithoutStoppingAnotherHeart(t *testing.T) {
	left, right, bud := at(-8, 0), at(8, 0), at(-12, 0)
	v, err := StartMature(hexes(), DefaultRules(), left, right)
	if err != nil {
		t.Fatal(err)
	}
	h := v.Hearts[left]
	h.Reserve, v.Hearts[right].Reserve = 60, 60
	v.Cells[bud].Investment = Gestation - 1
	injured := v.Cells[at(-11, 0)]
	injured.HP = 2
	if !v.Enclose(at(-7, 0)).Hit {
		t.Fatal("missed the left heart's lobe")
	}
	for range 2 {
		reserve := h.Reserve
		v.Step(100)
		if h.Reserve <= reserve || h.Contracting || injured.HP != 2 || v.Cells[bud].Investment != Gestation-1 {
			t.Fatal("local wound did not suspend peripheral repairs and gestation")
		}
		grew := false
		for _, c := range v.Cells {
			if c.Born == v.Beat {
				if c.Source != right {
					t.Fatal("wounded heart kept expanding")
				}
				grew = true
			}
		}
		if !grew {
			t.Fatal("one wound froze both hearts")
		}
	}
	v.Step(100)
	if v.Hearts[bud] == nil || injured.HP != Armor {
		t.Fatal("a lull should resume repairs and the pending birth")
	}
}

func TestDistantWoundDoesNotTriggerCoreDefence(t *testing.T) {
	root := at(0, 0)
	v, err := StartMature(hexes(), DefaultRules(), root)
	if err != nil {
		t.Fatal(err)
	}
	h := v.Hearts[root]
	h.Reserve = 60
	cut(t, v, at(-7, 0))
	area := len(v.Cells)
	v.Step(20)
	if len(v.Cells) <= area || h.Contracting {
		t.Fatal("outer loss made the entire front hoard energy")
	}
	if !v.Enclose(root).Hit {
		t.Fatal("missed the heart")
	}
	area = len(v.Cells)
	before := h.Reserve
	v.Step(20)
	if len(v.Cells) != area || h.Reserve <= before {
		t.Fatal("direct hit did not stop growth and conserve income")
	}
}

func TestContractionConsumesOnlyConnectedOuterShields(t *testing.T) {
	root := at(0, 0)
	v := launch(t, root)
	v.Beat, v.Power = 3, 5
	v.event = &event{response: Defending, settings: DefaultSettings()}
	h := v.Hearts[root]
	h.Mature = true
	h.Reserve = h.Capacity() - 3
	// A detached tip, a fresh landing, an embryo, a bare tile and the
	// core cannot contribute. The farthest eligible tile gives up both
	// shields before the near one pays the last unit.
	for _, q := range []int{2, 3, 4, 5, 6, 8} {
		v.Cells[at(q, 0)] = &Cell{HP: Armor}
	}
	v.Cells[at(4, 0)].HP = 1
	v.Cells[at(5, 0)].Investment = 11
	v.Cells[at(6, 0)].Born = v.Beat
	groups, fragments := v.partition()
	if len(fragments) != 1 {
		t.Fatal("missing detached tip")
	}
	v.contract(groups)
	if !v.Tissue(root).Contracting || h.Reserve != h.Capacity() || v.Cells[at(2, 0)].HP != 2 || v.Cells[at(3, 0)].HP != 1 {
		t.Fatal("wrong transfer or order", h)
	}
	for _, q := range []int{1, 5, 6, 8} {
		if v.Cells[at(q, 0)].HP != Armor {
			t.Fatalf("drained ineligible tile %d", q)
		}
	}
	v.contract(groups)
	if h.Contracting || v.Cells[at(2, 0)].HP != 2 {
		t.Fatal("full heart kept withdrawing")
	}
	h.Reserve -= 9
	v.contract(groups)
	if h.Reserve != h.Capacity()-8 || v.Cells[at(2, 0)].HP != 1 || v.Cells[at(4, 0)].HP != 1 {
		t.Fatal("created energy or consumed the last point of a tile")
	}
}

func TestEmergencyMovesRealEnergyOnTheBeatAndSurvivesRestore(t *testing.T) {
	v := openCombat(t)
	root := v.Centres()[0]
	for range v.Hearts[root].Reserve {
		v.Enclose(root)
	}
	if v.Hearts[root] != nil || v.Regulation().Response != Defending {
		t.Fatal("missing emergency")
	}
	for _, h := range v.Hearts {
		if h.Contracting || h.Reserve != matureReserve {
			t.Fatal("taking a hit recharged another heart between beats")
		}
	}
	v.Step(0)
	for _, h := range v.Hearts {
		if h.Contracting || h.Reserve != matureReserve {
			t.Fatal("idle world transferred energy")
		}
	}
	before := len(v.Cells)
	v.Step(1) // Too little income for a whole unit at any heart.
	lost, gained := 0, 0
	for id, c := range v.Cells {
		if h := v.Hearts[id]; h != nil {
			if !v.Tissue(id).Contracting || h.Reserve != matureReserve+shieldsPerBeat || c.HP != 0 {
				t.Fatalf("wrong heart state on the first contraction: %+v", h)
			}
			gained += h.Reserve - matureReserve
		} else {
			if c.HP < 1 || c.Core != 0 && c.HP != Armor || v.Tissue(id).Contracting {
				t.Fatal("contraction affected a lobe or freed a tile")
			}
			lost += Armor - c.HP
		}
	}
	if gained == 0 || lost != gained || len(v.Cells) != before {
		t.Fatalf("moved %d shields into %d energy, delta %d tiles", lost, gained, len(v.Cells)-before)
	}
	restored, err := Restore(v.ground, at(18, 18), v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	id := v.Centres()[0]
	if restored.Tissue(id) != v.Tissue(id) {
		t.Fatal("restoring changed the contraction")
	}
	s := DefaultSettings()
	s.Paused = true
	if err := restored.Tune(s); err != nil {
		t.Fatal(err)
	}
	restored.Step(1000)
	if restored.Tissue(id).Contracting || restored.Tissue(id).HP != v.Tissue(id).HP || restored.Beat != v.Beat {
		t.Fatal("paused event showed or charged a contraction")
	}
	s.Paused, s.Automatic = false, false
	if err := restored.Tune(s); err != nil {
		t.Fatal(err)
	}
	if restored.Tissue(id).Contracting || restored.Tissue(id).HP != v.Tissue(id).HP {
		t.Fatal("manual control left the emergency active or changed energy")
	}
	restored.Step(1)
	if restored.Hearts[id].Contracting {
		t.Fatal("manual mode kept withdrawing")
	}
}

func TestIsolatedHeartCannotDrawOrRevive(t *testing.T) {
	v := openCombat(t)
	roots := v.Centres()
	v.release(roots[0])
	root := roots[1]
	for _, n := range v.ground.Neighbours(root) {
		v.release(n)
	}
	h := v.Hearts[root]
	h.Reserve = 2
	if err := v.Tune(Settings{Automatic: true, Strength: 200, Contain: true}); err != nil {
		t.Fatal(err)
	}
	v.Step(1)
	if !v.defending() || h.Contracting || h.Reserve != 2 || !v.Exposed(root) {
		t.Fatalf("isolated heart drew from unreachable tissue: %+v", h)
	}
	if !v.Strike(root).Hit || h.Reserve != 1 || !v.Strike(root).Killed {
		t.Fatal("two energy must take exactly two hits before the next beat")
	}
	v.Step(10000)
	if v.Hearts[root] != nil || v.Cells[root] != nil {
		t.Fatal("income revived a dead heart")
	}
}
