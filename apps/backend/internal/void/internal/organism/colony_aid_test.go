package organism

import (
	"reflect"
	"testing"
)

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
		v.Cells[c.Site] = &Cell{Core: c.Site, Source: c.Site}
		v.Hearts[c.Site] = h
		groups = append(groups, &basin{colony: c, heart: h, links: 6, body: 9, edge: []uint32{h.Tile}})
		v.motion.colonies[c.Site] = c
	}
	return groups
}

func TestColonyAidNamesTheActualDonorAndUsesLiveConnectivity(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		for _, joined := range []bool{false, true} {
			v, _ := flightFixture(t)
			v.Power = 8
			a, b := aidLine(v, 144)[0], aidLine(v, 144)[0]
			donor, receiver := a, b
			if reverse {
				donor, receiver = b, a
			}
			if joined {
				a.connect(b)
			}
			receiver.heart.Reserve, receiver.links = 30, 3
			v.circulate([]*basin{a, b}, 2)
			patch := v.Tissue(receiver.heart.Tile)
			if donor.heart.Reserve != 142 || receiver.heart.Reserve != 32 || patch.AidFrom != donor.heart.Tile || patch.RemoteAid == joined {
				t.Fatalf("reverse=%t joined=%t: wrong transfer %+v", reverse, joined, patch)
			}
			v.event.settings.Paused = true
			if v.Tissue(receiver.heart.Tile).AidFrom != 0 {
				t.Fatal("paused flow")
			}
			v.event.settings.Paused = false
			v.release(donor.heart.Tile)
			if v.Tissue(receiver.heart.Tile).AidFrom != 0 {
				t.Fatal("dead donor still visible")
			}
		}
	}
}

func TestAidPrefersAStableVeinThenFallsBackAcrossTheCut(t *testing.T) {
	v, _ := flightFixture(t)
	v.Power = 8
	g := aidLine(v, 120, 144, 105, 25)
	r := g[3]
	r.connect(g[0])
	r.connect(g[2])
	r.lastDonor = g[2].heart.Tile
	v.circulate(g, 2)
	if r.heart.AidFrom != g[2].heart.Tile || r.heart.RemoteAid {
		t.Fatal("switched a working local connection to a fuller heart")
	}
	g[2].heart.Wounded = v.Beat
	v.circulate(g, 2)
	if r.heart.AidFrom != g[0].heart.Tile || r.heart.RemoteAid {
		t.Fatal("overlooked a local replacement")
	}
	g[0].heart.Wounded = v.Beat
	v.circulate(g, 2)
	if r.heart.AidFrom != g[1].heart.Tile || !r.heart.RemoteAid {
		t.Fatal("lost access to distant support")
	}
}

func TestColonyAidPrefersEstablishingThenAFlightThenBreeding(t *testing.T) {
	v, _ := flightFixture(t)
	v.Power = 8
	g := aidLine(v, 144, 28, 30, 122, 50)
	g[4].colony.hearts = 2
	g[3].colony.hearts = 2
	g[3].heart.Level = seedLevel
	v.motion.Charge = g[3].heart.Tile
	g[4].heart.Nest = 99
	v.circulate(g, 4)
	if g[0].heart.Reserve != 142 || g[1].heart.Reserve != 30 || g[3].heart.AidFrom != 0 {
		t.Fatal("one donor was spent twice, or the founder lost priority")
	}
	g[1].heart.Reserve, g[2].heart.Reserve = 42, 42
	v.circulate(g, 1)
	if g[3].heart.Reserve != 123 || g[4].heart.AidFrom != 0 {
		t.Fatal("did not honour the common budget or the charging parent")
	}
}

func TestConvoyCanPayForItsFirstOuterTile(t *testing.T) {
	v, _ := divisionFixture(t)
	f := launchDivision(t, v)
	for range f.Remaining {
		v.Step(2)
	}
	v.Beat++
	v.advanceMigration()
	groups, _ := v.partition()
	v.prepareColonies(groups)
	v.feed(groups)
	v.cuts(v.survey(groups))
	var pioneer, donor *basin
	for _, g := range groups {
		h := g.heart
		if h.Home != f.To {
			if g.links == 6 && g.body > 0 && h.Reserve > matureReserve+frontierBudget {
				donor = g
			}
			continue
		}
		if g.income != 0 || g.body != 0 {
			t.Fatal("a compact core collected income without tissue")
		}
		h.Reserve = matureReserve
		if pioneer == nil && v.growthSite(g) != 0 {
			pioneer = g
		}
	}
	if pioneer == nil || donor == nil {
		t.Fatal("expected a landing with an open edge and a solvent donor")
	}
	h := pioneer.heart
	floor := v.growthReserve(h)
	h.Reserve = floor + Armor - 1
	offer := []*basin{donor, pioneer}
	root := pioneer.root()
	root.land.hearts = 1
	v.circulate(offer, 1)
	root.land.hearts = divisionHearts
	pioneer.freshHit = true
	v.circulate(offer, 1)
	pioneer.freshHit = false
	if h.AidFrom != 0 {
		t.Fatal("an isolated or wounded heart received landing aid")
	}
	before, energy := len(v.Cells), donor.heart.Reserve
	v.circulate(offer, 2)
	if h.Aid != 1 || h.AidFrom != donor.heart.Tile || !h.RemoteAid || donor.heart.Reserve != energy-1 {
		t.Fatal("should transfer only the missing unit from a real donor")
	}
	v.tend(pioneer)
	if h.Reserve != floor || len(v.Cells) != before+1 {
		t.Fatal("the first purchase must pay full price and leave the defence reserve intact")
	}
}

func TestAidExtendsOneYoungPairBeforeAnEstablishedFront(t *testing.T) {
	v, _ := flightFixture(t)
	v.Power = 8
	g := aidLine(v, 120, 35, 40, 22)
	for i, r := range g[1:] {
		r.colony.hearts, r.colony.size = 2, 220
		r.cells = make([]uint32, 90+15*i)
	}
	g[3].colony.hearts = 3
	v.circulate(g, 2)
	if g[0].heart.Reserve != 118 || g[2].heart.Reserve != 42 || g[1].heart.Reserve != 35 || g[3].heart.Reserve != 22 {
		t.Fatal("the strongest young pair never gets to extend its territory")
	}
	// Once a flight is preparing it has priority over the next pair.
	g[3].heart.Level = seedLevel
	v.motion.Charge = g[3].heart.Tile
	v.circulate(g, 2)
	if g[3].heart.Reserve != 24 || g[1].heart.Reserve != 35 {
		t.Fatal("a growing pair delayed an existing departure")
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
		{"core under attack", func(v *Invasion, _, r *basin) { v.Cells[r.heart.Tile].Hit = v.Beat }},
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
			v.circulate(g, 4)
			if g[0].heart.Reserve != 144 || g[1].heart.AidFrom != 0 {
				t.Fatal("support leaked through a cut or a control")
			}
		})
	}
}

func TestColonyAidContinuesThroughASkinHitAndARestart(t *testing.T) {
	v, ground := flightFixture(t)
	v.event.cooldown = WindowBeats + gatherBeats
	flight := takeOff(t, v)
	for range flight.Remaining {
		v.Step(1)
	}
	v.Power = 8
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
		if h.AidFrom == 0 || !h.RemoteAid || h.Reserve <= 26 || run.Colonies()[1].Phase != "defending" {
			t.Fatalf("support stopped on the first hit: %+v", h)
		}
	}
	if !reflect.DeepEqual(v.Hearts, replay.Hearts) || !reflect.DeepEqual(v.Cells, replay.Cells) {
		t.Fatal("restarting changed the transfer")
	}
}

func TestColonyAidConservesEnergyWithOneSharedBudget(t *testing.T) {
	for seed := 0; seed < 128; seed++ {
		v := &Invasion{motion: &migration{}, event: &event{settings: DefaultSettings(), windowLimit: 100}, Beat: 100, Cells: map[uint32]*Cell{}, Hearts: map[uint32]*Heart{}}
		v.Power = 8
		groups := aidLine(v, 144, 43, 78, 135, 13, 22)
		groups = append(groups, aidLine(v, 129, 20, 64, 88)...)
		budget := seed % 7
		var before, after, paid int
		for i, g := range groups {
			g.heart.Reserve = 1 + (g.heart.Reserve+seed*3+i*11)%144
			before += g.heart.Reserve
		}
		v.circulate(groups, budget)
		for _, g := range groups {
			h := g.heart
			if h.Reserve <= 0 || h.Reserve > h.Capacity() || h.Aid > 2 {
				t.Fatalf("invalid allocation in case %d: %+v", seed, h)
			}
			after += h.Reserve
			paid += int(h.Aid)
		}
		if before != after || paid > budget {
			t.Fatalf("case %d: %d became %d, paid %d/%d", seed, before, after, paid, budget)
		}
	}
}
