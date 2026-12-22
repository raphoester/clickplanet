package void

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
		strength, growth, reserve int
		income                    float64
	}{
		{75, 60, 72, 6},
		{100, 60, 72, 8},
		{300, 60, 72, 24},
		{10, 8, 36, .8},
		{25, 20, 36, 2},
		{50, 40, 48, 4},
	} {
		h.Reserve, h.Credit = 40, 0
		if err := v.Tune(Settings{Strength: tt.strength, Automatic: true}); err != nil {
			t.Fatal(err)
		}
		if h.Reserve != 40 || v.event.allowance() != tt.growth || v.growthReserve(h) != tt.reserve {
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

func TestPowerMigrationRunsOnce(t *testing.T) {
	v := openCombat(t)
	for _, tc := range []struct{ old, want int }{{50, 19}, {100, 38}, {175, 66}, {200, 75}} {
		s := v.Checkpoint()
		s.MaxStrength, s.Settings.Strength, s.Settings.Paused = 0, tc.old, true
		s.Settings.Contain = true
		for i := 0; i < 2; i++ {
			got, err := Restore(v.ground, at(18, 18), s)
			if err != nil {
				t.Fatal(err)
			}
			settings := got.Regulation().Settings
			if settings.Strength != tc.want || !settings.Paused || !settings.Contain || !settings.Automatic ||
				len(got.Cells) != len(v.Cells) || len(got.Hearts) != len(v.Hearts) || got.Beat != v.Beat {
				t.Fatalf("restore %d at old %d: %+v", i, tc.old, settings)
			}
			if i == 0 && s.Settings.Strength != tc.old {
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

func TestCorePressureRedistributesOnlyFreshUsableIncome(t *testing.T) {
	roots := []uint32{at(-11, 0), at(0, 0), at(11, 0)}
	v, err := StartMature(hexes(), Rules{Typical: 5, Share: .4}, roots...)
	if err != nil {
		t.Fatal(err)
	}
	v.Beat, v.Power = 100, 5
	v.event = &event{origin: roots[0], single: true, settings: Settings{Strength: 75, Automatic: true}}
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
