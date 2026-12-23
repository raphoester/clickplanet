package organism

import (
	"math"
	"reflect"
	"testing"
)

// Each line starts with a well supplied parent. Subsequent entries are
// one-heart settlements, in arrival order, with two units of local income.
func aidLine(v *Invasion, reserves ...int) []*basin {
	start := len(v.motion.order)
	groups := make([]*basin, 0, len(reserves))
	for i, reserve := range reserves {
		c := &colony{size: 57, hearts: 1}
		c.Site, c.Line = uint32(start+i+1), uint32(start+1)
		c.Arrived = i
		if i == 0 {
			c.Established, c.size, c.hearts = true, 250, 2
		} else {
			groups[i-1].colony.next = c
		}
		h := &Heart{Tile: c.Site, Home: c.Site, Mature: true, Reserve: reserve}
		groups = append(groups, &basin{colony: c, heart: h, links: 6, body: 9, capacity: 9, income: 2})
		v.motion.order = append(v.motion.order, c)
	}
	return groups
}

func TestColonyAidSharesBetweenRecoveringChildrenAndNewest(t *testing.T) {
	v, _ := flightFixture(t)
	v.Power = 8
	groups := aidLine(v, 120, 25, 30, 50)
	v.redirectIncome(groups)
	for i, want := range []float64{.5, 2.25, 2.25, 3} {
		if got := groups[i].income; got != want {
			t.Fatalf("group %d has %g, want %g", i, got, want)
		}
	}
	// The poorest viable child gets the single stored unit.
	for i, want := range []int{119, 26, 30, 50} {
		if got := groups[i].heart.Reserve; got != want {
			t.Fatalf("group %d kept %d stored energy, want %d", i, got, want)
		}
	}
}

func TestColonyAidCannotCrossCutsOrOpeningLines(t *testing.T) {
	for _, block := range []string{"attack", "missing link", "lost body", "no activity", "pause", "contain", "defend", "brake", "underfunded", "repair", "gestation"} {
		t.Run(block, func(t *testing.T) {
			v, _ := flightFixture(t)
			v.Power = 8
			groups := aidLine(v, 144, 30, 20)
			other := aidLine(v, 20, 15)
			groups = append(groups, other...)
			switch block {
			case "attack":
				groups[1].colony.pressured = true
			case "missing link":
				groups[1].links = 5
			case "lost body":
				groups[1].body = 0
			case "no activity":
				v.Power = 0
			case "pause":
				v.event.settings.Paused = true
			case "contain":
				v.event.settings.Contain = true
			case "defend":
				v.event.response = Defending
			case "brake":
				v.event.response = Braking
			case "underfunded":
				groups[0].heart.Reserve = 71
			case "repair":
				groups[0].injured = []uint32{7}
			case "gestation":
				groups[0].buds = []uint32{7}
			}
			before := groups[0].heart.Reserve
			v.redirectIncome(groups)
			for i, want := range []int{before, 30, 20, 20, 15} {
				if g := groups[i]; g.income != 2 || g.heart.Reserve != want {
					t.Fatalf("unexpected transfer at %d, income %g reserve %d", i, g.income, g.heart.Reserve)
				}
			}
		})
	}
}

func TestColonySurplusHasOneGlobalBudgetAndRespectsReceiverLimits(t *testing.T) {
	v, _ := flightFixture(t)
	v.Power = 8
	groups := aidLine(v, 144, 30)
	groups = append(groups, aidLine(v, 120, 20)...)
	groups = append(groups, aidLine(v, 144, 15)...)
	groups[5].capacity = 3.75 // room for the fresh share, not another stored unit
	groups = append(groups, aidLine(v, 108, 12)...)
	v.redirectIncome(groups)
	for i, want := range []int{144, 30, 119, 21, 144, 15, 108, 12} {
		if got := groups[i].heart.Reserve; got != want {
			t.Fatalf("group %d reserve %d, want %d", i, got, want)
		}
	}
}

func TestColonyAidFindsTheNextLivingDescendantAfterALoss(t *testing.T) {
	v, _ := flightFixture(t)
	v.Power = 8
	groups := aidLine(v, 144, 30, 20)
	groups = append(groups, aidLine(v, 20, 10)...)
	for _, g := range groups {
		v.motion.colonies[g.heart.Home] = g.colony
	}
	parent, middle, child := groups[0], groups[1], groups[2]
	middle.colony.Attacked = v.Beat
	v.prepareColonies(groups)
	v.redirectIncome(groups)
	if child.income != 2 || child.heart.Reserve != 20 {
		t.Fatal("an attack on the intermediate colony did not cut the route")
	}
	// Repartition after the middle colony falls. Deliberately reverse the
	// input order so the chain must follow arrival times and opening lines.
	survivors := []*basin{groups[4], child, groups[3], parent}
	v.Beat++
	v.prepareColonies(survivors)
	v.redirectIncome(survivors)
	if parent.colony.next != child.colony || v.motion.colonies[middle.heart.Home] != nil ||
		parent.income != .5 || parent.heart.Reserve != 143 || child.income != 3.5 || child.heart.Reserve != 21 {
		t.Fatal("the living descendants failed to re-establish contact")
	}
	if groups[4].income != 2 || groups[4].heart.Reserve != 10 {
		t.Fatal("a poorer child of another opening site intercepted aid")
	}
}

func TestColonyAidProtectsItsOwnRecoveryAndRollingGrowthLimit(t *testing.T) {
	v, _ := flightFixture(t)
	v.Power = 8
	groups := aidLine(v, 108, 20)
	groups[0].colony.hearts = 1
	v.redirectIncome(groups)
	if groups[0].income != 2 || groups[0].heart.Reserve != 108 {
		t.Fatal("single remaining heart gave away its recovery budget")
	}
	for _, g := range groups {
		g.colony.aid = colonyAid{}
	}
	groups[0].heart.Reserve++
	v.event.windowLimit = len(v.Cells)
	v.redirectIncome(groups)
	if groups[1].income != 3.5 || groups[0].heart.Reserve != 109 || groups[1].heart.Reserve != 20 {
		t.Fatal("an exhausted growth allowance should allow fresh income but hold back stored energy")
	}
}

func TestColonyAidRestoresContactOnlyAfterQuiet(t *testing.T) {
	v, g := flightFixture(t)
	f := takeOff(t, v)
	for range f.Remaining {
		v.Step(1)
	}
	v.Hearts[at(8, 0)].Reserve = matureCapacity
	v.Hearts[f.To].Reserve = 26
	if !v.Strike(f.To - 3).Hit {
		t.Fatal("missing strike")
	}
	for range quietBeats / 2 {
		v.Step(3)
	}
	replay, err := Restore(g, 8000, v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	shared := false
	for step := 1; step <= 100; step++ {
		for _, sim := range []*Invasion{v, replay} {
			sim.Step(8)
			c := sim.motion.colonies[f.To]
			if want := step > quietBeats/2; c.aid.open != want || !want && c.aid.received > 0 {
				t.Fatalf("step %d after restart, received=%g, want contact=%t", step, c.aid.received, want)
			}
			shared = shared || c.aid.received > 0
		}
		if shared {
			break
		}
	}
	if !shared {
		t.Fatal("no aid resumed when the donor finished its own brood")
	}
	if !reflect.DeepEqual(v.Cells, replay.Cells) || !reflect.DeepEqual(v.Hearts, replay.Hearts) ||
		!reflect.DeepEqual(v.Checkpoint().Motion, replay.Checkpoint().Motion) {
		t.Fatal("contact diverged across restart")
	}
}

func TestColonyAidConservesIncomeAndReserves(t *testing.T) {
	for seed := 0; seed < 128; seed++ {
		v := &Invasion{motion: &migration{}, event: &event{settings: DefaultSettings(), windowLimit: 100}, Beat: 100}
		v.Power = 8
		groups := aidLine(v, 144, 43, 78, 135, 13, 22)
		groups = append(groups, aidLine(v, 129, 20, 64, 88)...)
		var before, after float64
		for i, g := range groups {
			g.capacity = 1 + float64((seed*19+5*i)%37)/4
			g.income = min(g.capacity, float64((seed+i*3)%29)/7)
			g.heart.Credit = float64((seed+11*i)%10) / 10
			g.colony.pressured = (i+seed)%7 == 0
			before += g.income + float64(g.heart.Reserve)
		}
		v.redirectIncome(groups)
		for _, g := range groups {
			if math.IsNaN(g.income) || g.income < 0 || g.income > g.capacity+1e-8 || g.heart.Reserve < 0 || g.heart.Reserve > g.heart.Capacity() {
				t.Fatalf("invalid allocation in case %d: %+v", seed, g)
			}
			after += g.income + float64(g.heart.Reserve)
		}
		if math.Abs(before-after) > 1e-8 {
			t.Fatalf("case %d changed total from %g to %g", seed, before, after)
		}
	}
}
