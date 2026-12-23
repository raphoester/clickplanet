package organism

import "testing"

func TestBareHeartCannotRechargeFromItsAttackers(t *testing.T) {
	root := at(0, 0)
	for _, mature := range []bool{false, true} {
		v := launch(t, root)
		v.Beat, v.Power = 100, 25
		h := v.Hearts[root]
		h.Mature, h.Reserve, h.Credit = mature, 12, 0.875
		for _, id := range v.ground.Neighbours(root) {
			cut(t, v, id)
		}
		v.event = &event{origin: root, settings: Settings{Strength: MaxStrength, Automatic: true, Contain: true}}
		v.event.startCombat(OpeningSize, 12)
		for left := 11; left >= 0; left-- {
			if hit := v.Strike(root); !hit.Hit || hit.Killed != (left == 0) {
				t.Fatal("a strike failed to drain one energy", left)
			}
			v.Step(40)
			if left == 0 {
				if len(v.Cells) != 0 || len(v.Hearts) != 0 {
					t.Fatal("the last heart revived")
				}
				break
			}
			if left == 6 {
				restored, err := Restore(v.ground, at(18, 18), v.Checkpoint())
				if err != nil {
					t.Fatal(err)
				}
				v = restored
			}
			if h := v.Hearts[root]; h == nil || h.Reserve != left || h.Credit != 0.875 || h.Contracting {
				t.Fatalf("isolated heart gained energy at maximum strength: %+v", h)
			}
		}
	}
}

func TestRegrownLobesCannotFundThemselves(t *testing.T) {
	root := at(0, 0)
	v := launch(t, root)
	h := v.Hearts[root]
	h.Mature, h.Reserve = true, 90
	v.Beat, v.Power = 100, 15
	v.event = &event{origin: root, settings: Settings{Strength: 175, Automatic: true}}
	v.event.startCombat(OpeningSize, 12)
	near := v.ground.Neighbours(root)
	for _, id := range near {
		cut(t, v, id)
	}
	repaired := false
	for remaining := 90; remaining > 0; {
		for range 6 {
			if v.Strike(root).Hit {
				remaining--
				continue
			}
			for _, id := range near {
				if v.Strike(id).Hit {
					remaining--
					break
				}
			}
		}
		v.Step(23)
		stored := h.Reserve
		for _, c := range v.Cells {
			stored += c.HP
		}
		repaired = repaired || len(v.Cells) > 1
		if stored != remaining || v.Beat > 115 {
			t.Fatalf("after %d hits, heart and lobes held %d energy, want %d", 90-remaining, stored, remaining)
		}
	}
	if !repaired || len(v.Hearts) != 0 {
		t.Fatal("paid repairs should delay direct attacks without requiring shields to finish")
	}
}

func TestSeveredBodyCannotImmediatelyCoverTheHeart(t *testing.T) {
	root, gap, tip := at(0, 0), at(1, 0), at(2, 0)
	v := launch(t, root)
	v.Cells[tip] = &Cell{HP: Armor, Source: root}
	for _, id := range v.ground.Neighbours(root) {
		cut(t, v, id)
	}
	v.Step(23)
	if v.Cells[gap] != nil || !v.Exposed(root) || v.Cells[tip].Sap != Armor {
		t.Fatal("the detached body spent energy or closed a fresh cut")
	}
	v.Step(23)
	if v.Cells[gap] == nil || v.Cells[gap].HP != Armor || v.Exposed(root) {
		t.Fatal("the direct route did not reopen after the grace beat")
	}
}

func TestSeveredShareIsNotRedistributed(t *testing.T) {
	left, right := at(-10, 0), at(10, 0)
	v, err := StartMature(hexes(), OutbreakRules(), left, right)
	if err != nil {
		t.Fatal(err)
	}
	v.Power = v.Rules.Typical
	// One missing lobe has ample capacity for this small share.
	n := v.ground.Neighbours(left)
	v.release(n[0])
	groups, _ := v.partition()
	v.feed(groups)
	a, b := v.Hearts[left], v.Hearts[right]
	if a.Credit != b.Credit || a.Reserve != b.Reserve || b.Reserve != matureReserve+1 {
		t.Fatal("the quieter front lost income below its rate limit")
	}
	for _, id := range n[1:] {
		v.release(id)
	}
	groups, _ = v.partition()
	before, credit := a.Reserve, a.Credit
	v.feed(groups)
	if a.Reserve != before || a.Credit != credit || b.Reserve != matureReserve+2 {
		t.Fatal("a cut-off share reached a living heart")
	}
}

func TestIncomeTracksLivingBodyAndAttachments(t *testing.T) {
	root := at(0, 0)
	v, err := StartMature(hexes(), OutbreakRules(), root)
	if err != nil {
		t.Fatal(err)
	}
	v.Power, v.Beat = 100, 100
	v.event = &event{origin: root, settings: Settings{Strength: 200}}
	h := v.Hearts[root]
	near := v.ground.Neighbours(root)
	// A full colony receives its usual 18 units. Reopening just
	// one route to the same body must not restore all 18 at once.
	for links := 6; links >= 0; links-- {
		groups, _ := v.partition()
		before := h.Reserve
		v.feed(groups)
		if gain := h.Reserve - before; gain != 3*links {
			t.Fatalf("%d attached lobes gave %d energy", links, gain)
		}
		if links > 0 {
			v.release(near[links-1])
		}
	}
	// One outer tile with six intact lobes cannot collect the income
	// of a continent. Committing it to an embryo stops collection too.
	v = launch(t, root)
	v.Power = 100
	skin := at(2, 0)
	v.Cells[skin] = &Cell{HP: Armor}
	for _, want := range []int{1, 0} {
		groups, _ := v.partition()
		before := v.Hearts[root].Reserve
		v.feed(groups)
		if got := v.Hearts[root].Reserve - before; got != want {
			t.Fatalf("small body collected %d, want %d", got, want)
		}
		v.Cells[skin].Investment = 1
	}
}

func TestLastHeartCanFallWithoutAPlayerShieldRing(t *testing.T) {
	// Four adjacent lobes, 132 energy and a large body just outside
	// the ring. Alternate cutting the repairs and striking the centre.
	root := at(0, 0)
	v, err := StartMature(hexes(), OutbreakRules(), root)
	if err != nil {
		t.Fatal(err)
	}
	v.Power, v.Beat = 15.5, 100
	v.event = &event{origin: root, settings: Settings{Strength: MaxStrength, Automatic: true}}
	v.event.startCombat(OpeningSize, 12)
	h := v.Hearts[root]
	h.Reserve = 132
	near := v.ground.Neighbours(root)
	for _, n := range []uint32{near[0], near[3]} {
		for range Armor {
			v.Enclose(n)
		}
	}
	for range 40 {
		for range 12 {
			if hit := v.Strike(root); hit.Killed {
				return
			} else if !hit.Hit {
				for _, id := range near {
					if v.Strike(id).Hit {
						break
					}
				}
			}
		}
		v.Step(23)
	}
	t.Fatalf("heart still at %d after a minute of focused attacks", h.Reserve)
}
