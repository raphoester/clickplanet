package organism

import (
	"math"
	"testing"
)

func TestNewColonyPaysForASleeveAndItsParentKeepsGrowing(t *testing.T) {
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
		if v.motion.colonies[f.From].next != daughter {
			t.Fatal("lost contact with the new colony")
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
	if tip == 0 || v.Hearts[tip] == nil || v.Hearts[tip].Home != f.To || !daughter.Established || v.motion.colonies[f.From].next != daughter {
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
	if cells() <= held || v.Colonies()[0].Phase != "growing" {
		t.Fatal("the previous colony froze after its daughter established")
	}
	held = cells()
	for id := range v.Cells {
		if id >= nextLand {
			v.release(id)
		}
	}
	for range 30 {
		v.Step(7)
	}
	if cells() <= held || len(v.Colonies()) != 1 || v.motion.colonies[f.From].next != nil {
		t.Fatal("the surviving colony never took over after the front was cleared")
	}
}

func TestColonySharesFreshIncomeAndOneHitCutsTheFlow(t *testing.T) {
	t.Run("settling", func(t *testing.T) { checkColonyIncome(t, false) })
	t.Run("established", func(t *testing.T) { checkColonyIncome(t, true) })
}

// Regression for an old landing left with 57 tiles and one heart. Its
// successor already has a pair, so it must rebuild on local income alone.
func TestOldColonyRebuildsItsPairAfterTheNextLanding(t *testing.T) {
	v, g := flightFixture(t)
	f := takeOff(t, v)
	for range f.Remaining {
		v.Step(1)
	}
	v.markCore(v.addHeart(f.To+3, 15))
	remaining := v.Hearts[at(8, 0)]
	remaining.Reserve = matureReserve
	for id := range v.Cells {
		if id < nextLand && id != remaining.Tile {
			v.release(id)
		}
	}
	tiles, _ := routes(g, []uint32{remaining.Tile}, 4)
	for _, id := range tiles[1:57] {
		v.Cells[id] = &Cell{HP: Armor, Source: remaining.Tile}
	}
	v.markCore(remaining)
	v.event.startCombat(len(v.Cells), len(v.Hearts))
	v.motion.colonies[f.From].Arrived = v.Beat - gatherBeats
	for range 400 {
		v.Step(6)
		c := v.motion.colonies[f.From]
		if c == nil || c.next == nil || c.next.Site != f.To {
			t.Fatal("lost the original colony or its successor")
		}
		if c.hearts >= 2 && c.size >= broodSize {
			return
		}
	}
	t.Fatalf("the old colony never replaced its second heart: %+v", v.Colonies())
}

func checkColonyIncome(t *testing.T, established bool) {
	v, _ := flightFixture(t)
	f := takeOff(t, v)
	for range f.Remaining {
		v.Step(1)
	}
	// Contact persists beyond the birth of the second heart.
	if established {
		child := v.addHeart(f.To+3, 15)
		v.markCore(child)
	}
	v.Hearts[f.To].Reserve = 30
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
		if v.motion.colonies[f.To].Established != established {
			t.Fatal("wrong recipient phase")
		}
		want := share
		if extra {
			want = share / 4
		}
		if math.Abs(total-income) > 1e-8 || math.Abs(home-want) > 1e-8 {
			t.Fatalf("wrong transfer, extra=%v home=%g, away=%g, pool=%g", extra, home, away, income)
		}
	}
	check(true)
	if result := v.Strike(f.To - 3); !result.Hit || result.Liberated {
		t.Fatal("expected a single nonlethal hit on ordinary tissue")
	}
	for range quietBeats {
		check(false)
		if got := v.Colonies()[1].Phase; got != "defending" {
			t.Fatalf("the cut colony reported %q during an interruption", got)
		}
	}
	check(true)
	if v.Colonies()[1].Phase == "defending" {
		t.Fatal("the colony still reported a cut after contact resumed")
	}
	v.Hearts[at(8, 0)].Reserve = 5
	check(false)
}

func TestColonyIncomeReachesTheYoungestWithoutDoubleCounting(t *testing.T) {
	v, _ := flightFixture(t)
	v.Power = 8
	old, parent, child := &colony{}, &colony{}, &colony{}
	old.Established, parent.Established = true, true
	old.hearts, parent.hearts = 2, 2
	old.size, parent.size = 200, 200
	parent.Arrived, child.Arrived = 1, 2
	old.next, parent.next = parent, child
	v.motion.order = []*colony{old, parent, child}
	groups := []*basin{
		{colony: old, heart: &Heart{Mature: true, Reserve: 90}, links: 6, body: 9, capacity: 9, income: 2},
		{colony: parent, heart: &Heart{Mature: true, Reserve: 90}, links: 6, body: 9, capacity: 9, income: 2},
		{colony: child, heart: &Heart{Mature: true, Reserve: 45}, links: 6, body: 9, capacity: 9, income: 2},
	}
	v.redirectIncome(groups)
	for i, want := range []float64{.5, .5, 5} {
		if got := groups[i].income; got != want {
			t.Fatalf("group %d got %g, want %g", i, got, want)
		}
	}
	// A nearly full founder draws only what fits, nearest parent first.
	groups[2].heart.Reserve = v.growthReserve(groups[2].heart) + 3*Armor - 3
	for _, g := range groups {
		g.colony.aid = colonyAid{}
		g.income = 2
	}
	v.redirectIncome(groups)
	if groups[0].income != 2 || groups[1].income != 1 || groups[2].income != 3 {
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
	if resumed.motion.colonies[f.From].next != resumed.motion.colonies[f.To] || !resumed.motion.colonies[f.To].Established {
		t.Fatal("forgot the first birth after an immediate loss")
	}
}
