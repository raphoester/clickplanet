package organism

import (
	"math"
	"reflect"
	"testing"
)

// Each line starts with a well supplied parent. Subsequent entries are
// one-heart settlements, in arrival order, with two units of local income.
func aidLine(v *Invasion, reserves ...int) []*basin {
	if v.motion.colonies == nil {
		v.motion.colonies = make(map[uint32]*colony)
	}
	start := len(v.motion.colonies)
	groups := make([]*basin, 0, len(reserves))
	for i, reserve := range reserves {
		c := &colony{size: 57, hearts: 1}
		c.Site, c.Line = uint32(start+i+1), uint32(start+1)
		c.Arrived = i
		if i == 0 {
			c.Established, c.size, c.hearts = true, 250, 2
		}
		h := &Heart{Tile: c.Site, Home: c.Site, Mature: true, Reserve: reserve, Level: aidLevel}
		groups = append(groups, &basin{colony: c, heart: h, links: 6, body: 9, capacity: 9, income: 2})
		v.motion.colonies[c.Site] = c
	}
	return groups
}

func TestColonyAidWorksBothWaysAcrossIndependentLandings(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		v, _ := flightFixture(t)
		v.Power = 8
		home, away := aidLine(v, 144)[0], aidLine(v, 144)[0]
		away.colony.Arrived = v.Beat - 10
		donor, receiver := home, away
		if reverse {
			donor, receiver = away, home
		}
		receiver.heart.Reserve = 30
		receiver.heart.Wounded = v.Beat
		receiver.links = 3
		v.redirectIncome([]*basin{home, away})
		if donor.income != .5 || donor.heart.Reserve != 143 || receiver.income != 3.5 || receiver.heart.Reserve != 31 || !receiver.heart.Aided {
			t.Fatalf("wrong transfer in reverse=%t: %g+%d, %g+%d", reverse, donor.income, donor.heart.Reserve, receiver.income, receiver.heart.Reserve)
		}
	}
}

func TestColonyAidPrioritisesWoundsThenFoundersThenBirths(t *testing.T) {
	for _, injury := range []bool{true, false} {
		v, _ := flightFixture(t)
		v.Power = 8
		g := aidLine(v, 144, 28, 30, 122)
		g[3].heart.Nest = 99
		if injury {
			g[2].heart.Wounded = v.Beat
		}
		v.redirectIncome(g)
		if g[0].heart.Reserve != 143 || g[0].income != .5 || g[3].heart.Aided || g[3].income != 2 || g[3].heart.Reserve != 122 {
			t.Fatal("unnecessary or duplicate spending")
		}
		if injury {
			if g[2].income != 3.5 || g[2].heart.Reserve != 31 || g[1].heart.Aided {
				t.Fatal("birth starved an injured heart")
			}
		} else if g[1].income != 2.75 || g[2].income != 2.75 || g[1].heart.Reserve != 29 || g[2].heart.Reserve != 30 {
			t.Fatal("founders did not share the pool or the single stored unit went to the wrong heart")
		}
	}
}

func TestColonyAidNeedsAFunctioningHeartAndSurplus(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*Invasion, *basin, *basin)
	}{
		{"cut", func(_ *Invasion, _, r *basin) { r.links = 2 }},
		{"no outer tissue", func(_ *Invasion, _, r *basin) { r.body = 0 }},
		{"spent", func(_ *Invasion, _, r *basin) { r.heart.Reserve = 0 }},
		{"donor under attack", func(v *Invasion, d, _ *basin) { d.heart.Wounded = v.Beat }},
		{"saving", func(_ *Invasion, d, _ *basin) { d.saving = true }},
		{"promised", func(_ *Invasion, d, _ *basin) { d.pledge = 1 }},
		{"brooding", func(_ *Invasion, d, _ *basin) { d.buds = []uint32{33} }},
		{"idle", func(v *Invasion, _, _ *basin) { v.Power = 0 }},
		{"paused", func(v *Invasion, _, _ *basin) { v.event.settings.Paused = true }},
		{"contained", func(v *Invasion, _, _ *basin) { v.event.settings.Contain = true }},
		{"braking", func(v *Invasion, _, _ *basin) { v.event.response = Braking }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, _ := flightFixture(t)
			v.Power = 8
			g := aidLine(v, 144, 28)
			tc.change(v, g[0], g[1])
			v.redirectIncome(g)
			if g[0].heart.Reserve != 144 || g[0].income != 2 || g[1].income != 2 || g[1].heart.Aided {
				t.Fatal("support leaked through a cut or a control")
			}
		})
	}
}

func TestColonyAidContinuesThroughAHitAndARestart(t *testing.T) {
	v, ground := flightFixture(t)
	// The reduced fixture starts with just one site. Exclude the automatic
	// expansion brake so we only measure the effect of a strike here.
	v.event.cooldown = WindowBeats + gatherBeats
	flight := takeOff(t, v)
	for range flight.Remaining {
		v.Step(1)
	}
	v.Hearts[flight.To].Reserve = 26
	v.Hearts[at(9, 0)].Reserve = matureCapacity
	if impact := v.Strike(flight.To - 3); !impact.Hit || impact.Liberated {
		t.Fatal("expected a scratch")
	}
	replay, err := Restore(ground, 8000, v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []*Invasion{v, replay} {
		run.Step(8)
		h := run.Hearts[flight.To]
		if !h.Aided || h.Reserve <= 26 || run.Colonies()[1].Phase != "defending" {
			t.Fatalf("support stopped on the first hit: %+v", h)
		}
	}
	if !reflect.DeepEqual(v.Hearts, replay.Hearts) || !reflect.DeepEqual(v.Cells, replay.Cells) {
		t.Fatal("restarting changed the transfer")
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
			if (i+seed)%7 == 0 {
				g.heart.Wounded = v.Beat
			}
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
