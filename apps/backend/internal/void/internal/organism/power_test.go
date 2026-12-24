package organism

import (
	"errors"
	"math"
	"testing"
)

func TestPowerScaleAndRollingLimit(t *testing.T) {
	root := at(0, 0)
	v, err := StartMature(hexes(), Rules{Typical: 5, Share: .4}, root)
	if err != nil {
		t.Fatal(err)
	}
	v.Beat, v.Power = 100, 5 // three ordinary units per beat
	v.event = &event{origin: root, single: true, settings: DefaultSettings()}
	v.event.startCombat(1200, 18)
	h := v.Hearts[root]
	groups, _ := v.partition()
	for _, tt := range []struct {
		strength, growth int
		income           float64
	}{
		{10, 6, .3},
		{25, 15, .75},
		{50, 30, 1.5},
		{75, 45, 2.25},
		{100, 60, 3},
		{200, 60, 6},
		{300, 60, 9},
	} {
		h.Reserve, h.Credit = 40, 0
		if err := v.Tune(Settings{Strength: tt.strength, Automatic: true}); err != nil {
			t.Fatal(err)
		}
		if h.Reserve != 40 || v.event.allowance() != tt.growth || v.growthReserve(h) != 72 {
			t.Fatalf("power %d, stored %d, growth %d, buffer %d", tt.strength, h.Reserve, v.event.allowance(), v.growthReserve(h))
		}
		v.feed(groups)
		if got := float64(h.Reserve-40) + h.Credit; math.Abs(got-tt.income) > 1e-10 {
			t.Fatalf("power %d gave %f income, want %f", tt.strength, got, tt.income)
		}
	}
	v.event.response = Braking
	v.event.settings.Strength = MinStrength
	if v.Regulation().Effective != 10 {
		t.Fatal("automatic brake went below minimum")
	}
	v.event.response = Defending
	v.event.settings.Strength = MaxStrength
	if v.Regulation().Effective != 300 {
		t.Fatal("automatic defence exceeded maximum")
	}
}

func TestRestorePreservesOperatorPower(t *testing.T) {
	v := openCombat(t)
	for _, tc := range []struct{ ceiling, strength int }{
		{0, 50},
		{0, 100},
		{0, 175},
		{0, 200},
		{300, 10},
		{300, 50},
		{300, 75},
		{300, 100},
		{300, 300},
	} {
		s := v.Checkpoint()
		s.MaxStrength, s.Settings.Strength, s.Settings.Paused = tc.ceiling, tc.strength, true
		s.Settings.Contain = true
		for i := 0; i < 2; i++ {
			got, err := Restore(v.ground, at(18, 18), s)
			if err != nil {
				t.Fatal(err)
			}
			settings := got.Regulation().Settings
			if settings.Strength != tc.strength || !settings.Paused || !settings.Contain || !settings.Automatic ||
				len(got.Cells) != len(v.Cells) || len(got.Hearts) != len(v.Hearts) || got.Beat != v.Beat {
				t.Fatalf("restore %d at %d: %+v", i, tc.strength, settings)
			}
			if i == 0 && s.Settings.Strength != tc.strength {
				t.Fatal("edited caller's checkpoint")
			}
			s = got.Checkpoint()
			if s.MaxStrength != MaxStrength {
				t.Fatal("missing calibration marker")
			}
		}
	}
	for _, tc := range []struct{ ceiling, strength int }{{0, 201}, {0, 49}, {301, 75}, {300, 9}, {300, 301}} {
		s := v.Checkpoint()
		s.MaxStrength, s.Settings.Strength = tc.ceiling, tc.strength
		if _, err := Restore(v.ground, at(18, 18), s); !errors.Is(err, ErrCheckpoint) {
			t.Fatal("invalid calibration accepted", tc, err)
		}
	}
}

func TestRestoreKeepsGrowthAlreadySpentAtHalfPower(t *testing.T) {
	g, v := twoShores(t)
	for range OpeningBeats {
		v.Step(0)
	}
	s := v.Checkpoint()
	s.Settings.Strength = 50
	s.Lows[0] = OpeningSize - 18
	s.WindowLimit = s.Lows[0] + 40 // saved under the previous growth rule
	s.Hearts[0].Reserve, s.Hearts[0].Credit = 83, .75
	got, err := Restore(g, at(18, 18)+4000, s)
	if err != nil {
		t.Fatal(err)
	}
	if r := got.Regulation(); r.Effective != 50 || r.GrowthLeft != 12 {
		t.Fatalf("want 30 allowed minus 18 spent, got %+v", r)
	}
	if h := got.Hearts[s.Hearts[0].Tile]; h.Reserve != 83 || h.Credit != .75 {
		t.Fatal("restart changed stored energy", h)
	}
}

func TestStoredSupplyFollowsActivityAndPower(t *testing.T) {
	// With five world clicks/s, baseline income is three per beat. Ten
	// beats allow 18 units of aid, even with ample savings and routes.
	left, right := at(-5, 0), at(5, 0)
	v, err := StartMature(hexes(), Rules{Typical: 5, Share: .4}, left, right)
	if err != nil {
		t.Fatal(err)
	}
	v.event = &event{origin: left, single: true, settings: DefaultSettings()}
	v.event.startCombat(OpeningSize, 2)
	groups, _ := v.partition()
	for _, tt := range []struct {
		power, strength, want int
	}{
		{0, 300, 0}, {5, 50, 9}, {5, 100, 18}, {5, 200, 36}, {50, 300, 60},
	} {
		v.Power, v.Beat = float64(tt.power), 100
		if err := v.Tune(Settings{Strength: tt.strength, Automatic: true}); err != nil {
			t.Fatal(err)
		}
		recipient, donor := v.Hearts[left], v.Hearts[right]
		recipient.Reserve, donor.Reserve = 1, donor.Capacity()
		for range 10 {
			recipient.Wounded = v.Beat
			v.support(groups)
			v.Beat++
		}
		if got, paid := recipient.Reserve-1, donor.Capacity()-donor.Reserve; got != tt.want || got != paid {
			t.Fatalf("%d clicks/s at %d%%: got %d, paid %d, want %d", tt.power, tt.strength, got, paid, tt.want)
		}
	}
}

func TestSupplyRoundsOnlyTheCurrentBeatAcrossBurstsAndRestarts(t *testing.T) {
	v := openCombat(t)
	v.Beat = 26000
	v.Rules = Rules{Typical: 5, Share: .4}
	if err := v.Tune(Settings{Strength: 10, Automatic: true}); err != nil {
		t.Fatal(err)
	}
	// A burst followed by enough silence to trip the idle cutoff. The
	// cumulative allowance can trail the rate by less than one unit.
	var total float64
	var allowed int
	for i := range 200 {
		if i == 83 {
			s := v.Checkpoint()
			restored, err := Restore(v.ground, at(18, 18), s)
			if err != nil {
				t.Fatal(err)
			}
			if restored.event.supplyRemainder != v.event.supplyRemainder {
				t.Fatal("restart lost fractional supply")
			}
			v = restored
		}
		v.Beat++
		v.Observe([]int{20, 20, 0, 0, 0, 0}[i%6])
		total += .60 * .10 * v.Rules.Income(v.Power)
		allowed += v.nextSupplyLimit()
		if gap := total - float64(allowed); gap < -.001 || gap > 1.001 {
			t.Fatalf("beat %d allowed %d for %.3f supply", i, allowed, total)
		}
	}
	s := v.Checkpoint()
	for _, invalid := range []int{-1, supplyPrecision} {
		s.SupplyRemainder = invalid
		if _, err := Restore(v.ground, at(18, 18), s); !errors.Is(err, ErrCheckpoint) {
			t.Fatal("invalid fractional supply accepted", invalid, err)
		}
	}
}

func TestWorldHitsBrieflyReduceOnlyLocalIncome(t *testing.T) {
	for _, mode := range []string{"partial", "several", "liberated", "core"} {
		t.Run(mode, func(t *testing.T) {
			v, _ := flightFixture(t)
			v.Power = v.Rules.Typical
			v.partition()
			centre := at(0, 0)
			switch mode {
			case "partial":
				v.Enclose(at(0, 4))
			case "several":
				v.Enclose(at(0, 4))
				v.Enclose(at(0, 5))
			case "liberated":
				for range Armor {
					v.Enclose(at(0, 4))
				}
			case "core":
				v.Enclose(centre)
			}
			share := v.Rules.Income(v.Power) / float64(len(v.Hearts))
			for beat := 1; beat <= 5; beat++ {
				v.Beat++
				groups, _ := v.partition()
				v.feed(groups)
				for _, g := range groups {
					want := share
					if g.heart.Tile == centre && beat <= 4 {
						want *= .75
					}
					if math.Abs(g.income-want) > 1e-10 {
						t.Fatalf("beat %d heart %d collected %f, want %f", beat, g.heart.Tile, g.income, want)
					}
				}
			}
		})
	}
}

func TestCorePressureRedistributesOnlyFreshUsableIncome(t *testing.T) {
	roots := []uint32{at(-11, 0), at(0, 0), at(11, 0)}
	v, err := StartMature(hexes(), Rules{Typical: 5, Share: .4}, roots...)
	if err != nil {
		t.Fatal(err)
	}
	v.Beat, v.Power = 100, 5
	v.event = &event{origin: roots[0], single: true, settings: Settings{Strength: 200, Automatic: true}}
	v.event.startCombat(1200, 3)
	groups, _ := v.partition()
	check := func(want [3]int) {
		t.Helper()
		before := [3]int{}
		for i, id := range roots {
			before[i] = v.Hearts[id].Reserve
		}
		v.feed(groups)
		total := 0
		for i, id := range roots {
			gain := v.Hearts[id].Reserve - before[i]
			total += gain
			if gain != want[i] {
				t.Fatalf("heart %d got %d instead of %d", i, gain, want[i])
			}
		}
		if total > 6 {
			t.Fatal("created energy", total)
		}
	}
	check([3]int{2, 2, 2})
	first := v.Hearts[roots[0]]
	first.Wounded = v.Beat
	check([3]int{2, 2, 2}) // losing ordinary territory is not a core attack
	v.Cells[first.Tile].Hit = v.Beat
	check([3]int{4, 1, 1})
	v.event.settings.Strength = 100
	check([3]int{1, 1, 1}) // no bonus to redirect at baseline
	v.event.settings.Strength = 200
	v.event.settings.Automatic = false
	check([3]int{2, 2, 2})
	v.event.settings.Automatic = true
	first.Reserve = first.Capacity() - 2
	check([3]int{2, 2, 2}) // no excess can fit at the recipient
	first.Reserve = 10
	for _, id := range v.ground.Neighbours(first.Tile) {
		v.release(id)
	}
	groups, _ = v.partition()
	check([3]int{0, 2, 2}) // isolation cannot subsidize or receive the bonus
}

func TestThreatenedHeartFinishesAnAdvancedConnectedEmbryo(t *testing.T) {
	for _, scenario := range []string{"connected", "severed", "idle", "early", "manual", "last energy"} {
		t.Run(scenario, func(t *testing.T) {
			root, near, far := at(0, 0), at(-3, 0), at(5, 0)
			v, err := StartMature(hexes(), OutbreakRules(), root)
			if err != nil {
				t.Fatal(err)
			}
			v.event = &event{origin: root, settings: Settings{Automatic: scenario != "manual", Strength: 75}, single: true}
			v.event.startCombat(400, 6)
			v.Beat, v.Power = 480, 10
			h := v.Hearts[root]
			h.Reserve = 19
			v.Cells[near].Investment = 13
			v.Cells[far].Investment = 24
			switch scenario {
			case "severed":
				for y := -7; y <= 7; y++ {
					v.release(at(4, y))
				}
			case "idle":
				v.Power = 0
			case "early":
				v.Cells[far].Investment = 19
			case "last energy":
				h.Reserve = 1
			}
			initial := h.Reserve
			for range 2 {
				h.Wounded, v.Cells[root].Hit = v.Beat, v.Beat
				groups, _ := v.partition()
				v.tend(groups[0])
				v.Beat++
			}
			if scenario == "connected" {
				if v.Hearts[far] == nil || v.Hearts[far].Reserve != Gestation/2 || h.Reserve != initial-6 || v.Cells[near].Investment != 13 {
					t.Fatal("the parent must pay the remaining six energy for the most advanced bud")
				}
			} else if v.Hearts[far] != nil || h.Reserve != initial {
				t.Fatal("unsupported birth or expense", h.Reserve, v.Cells[far])
			}
		})
	}
}
