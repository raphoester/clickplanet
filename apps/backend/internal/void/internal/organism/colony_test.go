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
	v, _ := flightFixture(t)
	f := takeOff(t, v)
	for range f.Remaining {
		v.Step(1)
	}
	// A second chamber on this front, even while young, activates the
	// transfer. The whole world's available income is still fixed.
	child := v.addHeart(f.To+3, 15)
	v.markCore(child)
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
		if math.Abs(total-income) > 1e-8 || (away > 2*share+1e-8) != extra || (home < share-1e-8) != extra {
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
