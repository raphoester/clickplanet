package organism

import (
	"math"
	"testing"
)

func TestNewColonyPaysForASleeveBeforeTheHandover(t *testing.T) {
	v, _ := flightFixture(t)
	f := takeOff(t, v)
	for range f.Remaining {
		v.Step(1)
	}
	daughter := v.motion.colonies[f.To]
	var tip uint32
	for range 200 {
		if daughter.hearts >= 2 {
			break
		}
		if v.motion.colonies[f.From].resting() {
			t.Fatal("abandoned the parent before the second heart")
		}
		v.Step(7)
		if tip == 0 && daughter.Shoot.Length == firstLeg {
			id := daughter.Shoot.tip()
			if c := v.Cells[id]; c != nil && c.Investment > 0 {
				tip = id
				full, ok := v.disk(tip)
				if !ok {
					t.Fatal("new heart planned on a coast")
				}
				for _, tile := range full {
					if v.Cells[tile] == nil || v.Cells[tile].Source != f.To {
						t.Fatalf("premature embryo, missing cover at %d", tile)
					}
				}
			}
		}
	}
	if tip == 0 || v.Hearts[tip] == nil || v.Hearts[tip].Home != f.To || !daughter.Established || !v.motion.colonies[f.From].resting() {
		t.Fatalf("missing second heart, tip=%d colonies=%+v", tip, v.Colonies())
	}
	if daughter.Shoot.Leader != tip || daughter.Shoot.Behind != f.To {
		t.Fatal("the new heart did not inherit the direction of growth")
	}
	cells := func() int {
		n := 0
		for id := range v.Cells {
			if id < nextLand {
				n++
			}
		}
		return n
	}
	held := cells()
	for range 40 {
		v.Step(7)
	}
	if cells() != held {
		t.Fatal("the previous colony kept purchasing new land")
	}
	for id := range v.Cells {
		if id >= nextLand {
			v.release(id)
		}
	}
	for range 30 {
		v.Step(7)
	}
	if cells() <= held || len(v.Colonies()) != 1 || v.motion.colonies[f.From].resting() {
		t.Fatal("the surviving colony never took over after the front was cleared")
	}
}

func TestColonyOnlySharesFreshIncomeAndOneHitCutsTheFlow(t *testing.T) {
	t.Run("settling", func(t *testing.T) { checkColonyIncome(t, false) })
	t.Run("established", func(t *testing.T) { checkColonyIncome(t, true) })
}

func checkColonyIncome(t *testing.T, established bool) {
	v, _ := flightFixture(t)
	f := takeOff(t, v)
	for range f.Remaining {
		v.Step(1)
	}
	// Only the second chamber retires the parent from expansion.
	if established {
		child := v.addHeart(f.To+3, 15)
		v.markCore(child)
	}
	v.Hearts[at(8, 0)].Reserve = matureCapacity
	v.Power = 8
	check := func(extra bool) {
		t.Helper()
		v.Beat++
		groups, _ := v.partition()
		v.prepareColonies(groups)
		v.feed(groups)
		income := v.Rules.Income(v.Power)
		share := income / float64(len(groups))
		var total, home, away float64
		for _, g := range groups {
			total += g.income
			if g.income < 0 || g.income > g.capacity+1e-8 {
				t.Fatal("collection outside capacity")
			}
			if g.heart.Home == f.From {
				home += g.income
			} else {
				away += g.income
			}
		}
		if v.motion.colonies[f.From].resting() != established {
			t.Fatal("wrong donor phase")
		}
		want := share
		if extra && !established {
			want = share / 4
		}
		if math.Abs(total-income) > 1e-8 || (home < share-1e-8) != extra ||
			!established && math.Abs(home-want) > 1e-8 {
			t.Fatalf("wrong transfer, extra=%v home=%g, away=%g, pool=%g", extra, home, away, income)
		}
	}
	check(true)
	if result := v.Strike(f.To - 3); !result.Hit || result.Liberated {
		t.Fatal("expected a single nonlethal hit on ordinary tissue")
	}
	for range quietBeats {
		check(false)
	}
	check(true)
	v.Hearts[at(8, 0)].Reserve = 5
	check(false)
}

func TestColonyIncomeGoesToOneFounderWithoutRelay(t *testing.T) {
	v, _ := flightFixture(t)
	v.Power = 8
	old, parent, child := &colony{}, &colony{}, &colony{}
	old.successor, parent.founding = parent, child
	groups := []*basin{
		{colony: old, heart: &Heart{Mature: true, Reserve: matureCapacity}, body: 9, capacity: 9, income: 2},
		{colony: parent, heart: &Heart{Mature: true, Reserve: matureCapacity}, body: 9, capacity: 9, income: 2},
		{colony: child, heart: &Heart{Mature: true, Reserve: 45}, body: 9, capacity: 9, income: 2},
	}
	v.redirectIncome(groups)
	for i, want := range []float64{.5, .5, 5} {
		if got := groups[i].income; got != want {
			t.Fatalf("group %d got %g, want %g", i, got, want)
		}
	}
	// A nearly full founder returns unused income proportionally.
	child.offer, child.room = 0, 0
	groups[2].heart.Reserve = matureCapacity - 3
	for _, g := range groups {
		g.income = 2
	}
	v.redirectIncome(groups)
	if groups[0].income != 1.5 || groups[1].income != 1.5 || groups[2].income != 3 {
		t.Fatal("founder consumed more than it could store")
	}
}

func TestMigrationNeedsACompanionInItsOwnColony(t *testing.T) {
	v, _ := flightFixture(t)
	other := at(8, 0)
	v.motion.found(other, other, 0)
	v.Hearts[other].Home = other
	v.Step(7)
	if v.Migration().From != 0 || len(v.Colonies()) != 2 {
		t.Fatal("borrowed a neighbouring line's only heart")
	}
}

func TestFirstBirthSurvivesAHitBeforeTheNextPartition(t *testing.T) {
	v, g := flightFixture(t)
	f := takeOff(t, v)
	for range f.Remaining {
		v.Step(1)
	}
	child := f.To + 3
	v.incubate(child, Gestation)
	for v.Hearts[child] != nil {
		v.Enclose(child)
	}
	resumed, err := Restore(g, 8000, v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	resumed.Step(1)
	if !resumed.motion.colonies[f.From].resting() || !resumed.motion.colonies[f.To].Established {
		t.Fatal("forgot the first birth after an immediate loss")
	}
}
