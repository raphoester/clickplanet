package organism

import (
	"errors"
	"reflect"
	"testing"
)

const nextLand = 4000

type migrationField struct{ *field }

func (f migrationField) Proximity(a, b uint32) float64 {
	if a/nextLand == b/nextLand {
		return 1
	}
	return 0
}

func (f migrationField) LandingSites(from, _ uint32, _ bool) []uint32 {
	if from < nextLand {
		return []uint32{at(0, 0) + nextLand}
	}
	return nil
}

func (f migrationField) LandingSite(id uint32) Site { return f.Site(id) }

// Two disjoint plains. Two helpers have exactly enough surplus to
// finance the landing when the central heart is full.
func flightFixture(t *testing.T) (*Invasion, migrationField) {
	t.Helper()
	field := hexes()
	for id, near := range field.links {
		if id < nextLand {
			for _, n := range near {
				field.links[id+nextLand] = append(field.links[id+nextLand], n+nextLand)
			}
		}
	}
	g := migrationField{field}
	origin, other := at(0, 0), at(9, 0)
	v, err := Start(g, OutbreakRules(), origin, other, at(-9, 0))
	if err != nil {
		t.Fatal(err)
	}
	tiles, _ := routes(g, []uint32{origin}, 11)
	for _, id := range tiles {
		if v.Cells[id] == nil {
			v.Cells[id] = &Cell{HP: Armor}
		}
	}
	for _, h := range v.Hearts {
		h.Home, h.Mature, h.Reserve, h.Level = origin, true, matureCapacity, seedLevel
		v.markCore(h)
	}
	v.Hearts[origin].Reserve, v.Hearts[origin].Credit = matureCapacity, 0.625
	v.Beat = OpeningBeats + CounterBeats + 1
	v.event = &event{origin: origin, single: true, settings: DefaultSettings()}
	v.event.settings.Automatic = true
	v.event.startCombat(len(v.Cells), 3)
	v.motion = newMigration(g)
	v.motion.found(origin, origin, 0)
	v.motion.Wait = 1
	return v, g
}

func takeOff(t *testing.T, v *Invasion) Flight {
	t.Helper()
	v.Step(1)
	f := v.Migration()
	if f.From != at(0, 0) || f.To != at(0, 0)+nextLand || f.Remaining != gatherBeats+FlightBeats || f.Held {
		t.Fatalf("unexpected departure: %+v", f)
	}
	return f
}

func TestMigrationPlantsAPaidDaughterWithoutMovingHerParent(t *testing.T) {
	v, _ := flightFixture(t)
	size := len(v.Cells)
	parent := v.Hearts[at(0, 0)]
	f := takeOff(t, v)
	before := v.Cells[f.From].Born
	for left := f.Remaining; left > 0; left-- {
		if v.Migration().Remaining != left || v.Hearts[f.From] != parent || v.Cells[f.To] != nil || len(v.Cells) != size || parent.Reserve != matureCapacity {
			t.Fatalf("partial transfer with %d beats remaining", left)
		}
		v.Step(1)
	}
	child := v.Hearts[f.To]
	if v.Migration() != (Flight{}) || v.Hearts[f.From] != parent || child == nil || child == parent || len(v.Hearts) != 4 || len(v.Cells) < size+matureSize ||
		!child.Mature || child.Reserve != seedEnergy+seedAid || child.Credit != 0 || child.Home != f.To || child.Tile != f.To || v.motion.Wait != migrationRest ||
		v.Cells[f.From].Born != before || parent.Reserve < seedEnergy || parent.Reserve > seedEnergy+1 {
		t.Fatalf("unexpected birth: parent=%+v child=%+v area=%d", parent, child, len(v.Cells))
	}
	var arrived int
	for id := range v.Cells {
		if id >= nextLand {
			arrived++
		}
	}
	if arrived != matureSize {
		t.Fatalf("new footprint contains %d tiles", arrived)
	}
	dst, _ := v.disk(f.To)
	src, _ := v.disk(f.From)
	for i, id := range dst {
		c := v.Cells[id]
		if c == nil || c.Source != f.To || c.Born != v.Beat || v.Cells[src[i]] == nil || (i != 0 && c.HP != Armor) || (c.Core == f.To) != (i < 19) {
			t.Fatalf("wrong source or destination at ring index %d: %+v", i, c)
		}
	}
	if !v.Exposed(dst[36]) || v.Exposed(f.To) || v.Erupting() {
		t.Fatal("lost normal attack rules")
	}
	if got := v.Colonies(); !reflect.DeepEqual(got, []Colony{{f.From, 3, "advancing"}, {f.To, 1, "settling"}}) {
		t.Fatalf("wrong birth: %+v", got)
	}
	if w := v.SeedWindow(); w.LandedFrom != f.From || w.ColonyTiles != arrived {
		t.Fatalf("missing the confirmed parent or actual colony size: %+v", w)
	}
	v.Step(1)
	if v.SeedWindow().LandedFrom != 0 {
		t.Fatal("announced the same birth twice")
	}
}

func TestMigrationRespectsTheLiveClockAndGrowthControls(t *testing.T) {
	v, _ := flightFixture(t)
	f := takeOff(t, v)
	tune := func(settings Settings) {
		t.Helper()
		if err := v.Tune(settings); err != nil {
			t.Fatal(err)
		}
	}
	s := DefaultSettings()
	s.Paused = true
	tune(s)
	v.Step(1)
	if !v.Migration().Held || v.Enclose(f.From).Hit {
		t.Fatal("paused flight was live")
	}
	s.Paused, s.Contain = false, true
	tune(s)
	for range 25 {
		v.Step(1)
	}
	if !v.Migration().Held || v.Migration().Remaining != f.Remaining || v.Cells[f.To] != nil {
		t.Fatal("containment allowed transit")
	}
	for range idleBeats {
		v.Step(0)
	}
	tune(DefaultSettings())
	v.Step(0)
	if !v.Migration().Held || v.Migration().Remaining != f.Remaining {
		t.Fatal("moved on an idle planet")
	}
	v.Step(1)
	if v.Migration().Held || v.Migration().Remaining != f.Remaining-1 {
		t.Fatal("flight failed to resume")
	}
	v.End()
	if v.Migration() != (Flight{}) || len(v.Colonies()) != 0 {
		t.Fatal("stale flight after stop")
	}
}

func TestMigrationSeparatesNetGrowthFromEmergencyResponses(t *testing.T) {
	v, _ := flightFixture(t)
	f := takeOff(t, v)
	e := v.event
	// Use up the ordinary allowance without triggering a change in power.
	e.lows[e.cursor] = len(v.Cells) - e.allowance()
	e.cooldown = WindowBeats
	v.Step(1)
	if v.Migration().Remaining != f.Remaining-1 {
		t.Fatal("an exhausted net growth allowance pinned a living colony")
	}
	e.response, e.hold = Braking, 3
	v.Step(1)
	if trip := v.Migration(); !trip.Held || trip.Remaining != f.Remaining-1 {
		t.Fatal("automatic braking failed to hold the spore")
	}
	e.response, e.hold = Defending, 3
	v.Step(1)
	if v.Migration() != (Flight{}) || v.Hearts[f.From] == nil || v.Hearts[f.To] != nil || v.SeedWindow().LandedFrom != 0 {
		t.Fatal("emergency defence did not cancel the migration")
	}
}

func TestMigrationNeverEscapesASiegeOrStealsProtectedLand(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Invasion, migrationField, Flight)
	}{
		{"strike on lobe", func(v *Invasion, _ migrationField, f Flight) { v.Enclose(f.From + 2) }},
		{"direct hit", func(v *Invasion, _ migrationField, f Flight) { v.Enclose(f.From) }},
		{"shield on arrival", func(_ *Invasion, g migrationField, f Flight) { g.blocked.Add(f.To + 3) }},
		{"last companion lost", func(v *Invasion, _ migrationField, _ Flight) { v.release(at(9, 0)); v.release(at(-9, 0)) }},
		{"killed in flight", func(v *Invasion, _ migrationField, f Flight) {
			for v.Hearts[f.From] != nil {
				v.Enclose(f.From)
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			v, g := flightFixture(t)
			f := takeOff(t, v)
			for range f.Remaining - 1 {
				v.Step(1)
			}
			test.change(v, g, f)
			killed := v.Hearts[f.From] == nil
			v.Step(1)
			if v.Migration() != (Flight{}) || v.Cells[f.To] != nil || killed != (v.Hearts[f.From] == nil) {
				t.Fatalf("unsafe landing after %s", test.name)
			}
			for id := range v.Cells {
				if id >= nextLand {
					t.Fatalf("partial arrival at %d", id)
				}
			}
		})
	}
}

func TestFlightChargesOnlyMaximumHeartsAndKeepsItsTarget(t *testing.T) {
	v, g := flightFixture(t)
	h := v.Hearts[at(0, 0)]
	v.Hearts[at(-9, 0)].Level = broodLevel
	v.Hearts[at(9, 0)].Level = broodLevel
	h.Reserve = matureCapacity - 2
	v.Step(1)
	if v.Migration().From != 0 || v.motion.Charge != h.Tile {
		t.Fatal("launched before reaching full energy")
	}
	cloned, err := Restore(g, 8000, v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	for range 40 {
		v.Step(2)
		cloned.Step(2)
		if v.Migration() != cloned.Migration() {
			t.Fatal("reloading changed the planned birth")
		}
		if trip := v.Migration(); trip.From != 0 {
			if trip.From != h.Tile || h.Reserve != matureCapacity {
				t.Fatal("wrong parent or level")
			}
			if !v.Enclose(at(0, 6)).Hit || v.Migration() != trip {
				t.Fatal("peripheral scratch aborted a protected birth")
			}
			return
		}
	}
	t.Fatal("expansion prevented the heart from filling")
}

func TestMigrationCheckpointGuardsAndLegacySaves(t *testing.T) {
	v, g := flightFixture(t)
	f := takeOff(t, v)
	for _, mutate := range []func(*Checkpoint){
		func(s *Checkpoint) { s.Motion.Seed.To = f.From },
		func(s *Checkpoint) { s.Motion.Seed.Remaining = -1 },
		func(s *Checkpoint) { s.Motion.Charge = 0 },
		func(s *Checkpoint) { s.Motion.Charge = at(-9, 0) },
		func(s *Checkpoint) { s.Motion.Flight = s.Motion.Seed },
		func(s *Checkpoint) { s.Motion.Seed.Held = true },
		func(s *Checkpoint) { s.Hearts[0].Nest = 8001 },
		func(s *Checkpoint) { s.Motion.Wait = 1 },
		func(s *Checkpoint) { s.Motion.Colonies[0].Shoot.Length = fullLeg + 1 },
		func(s *Checkpoint) { s.Motion.Colonies[0].Shoot = shoot{Leader: f.From, Length: fullLeg} },
		func(s *Checkpoint) { s.Hearts[0].Home = f.To },
	} {
		s := v.Checkpoint()
		mutate(s)
		if _, err := Restore(g, 8000, s); !errors.Is(err, ErrCheckpoint) {
			t.Fatal("resumed an invalid migration")
		}
	}
	s := v.Checkpoint()
	s.Motion = nil
	for i := range s.Hearts {
		s.Hearts[i].Home = 0
	}
	old, err := Restore(g, 8000, s)
	if err != nil {
		t.Fatal(err)
	}
	old.Step(1)
	if old.Migration() != (Flight{}) || old.motion.Wait != migrationRest-1 || len(old.Colonies()) != 1 {
		t.Fatal("old checkpoint started a surprise flight")
	}
}

func TestMigrationRestAfterUpgrade(t *testing.T) {
	v, g := flightFixture(t)
	for _, wait := range []int{0, 1, retryRest, 120, 121, 599, 600} {
		s := v.Checkpoint()
		s.Motion.Wait = wait
		resumed, err := Restore(g, 8000, s)
		if err != nil {
			t.Fatalf("restore with %d beats left: %v", wait, err)
		}
		want := min(wait, migrationRest)
		if resumed.motion.Wait != want || resumed.Checkpoint().Motion.Wait != want {
			t.Fatalf("saved wait %d became %d, want %d", wait, resumed.motion.Wait, want)
		}
	}
	for _, invalid := range []int{-1, 601} {
		s := v.Checkpoint()
		s.Motion.Wait = invalid
		if _, err := Restore(g, 8000, s); !errors.Is(err, ErrCheckpoint) {
			t.Fatalf("accepted invalid wait %d", invalid)
		}
	}
}

func TestMigrationCountsNinetyActiveSeconds(t *testing.T) {
	v, _ := flightFixture(t)
	v.motion.Wait = migrationRest
	v.Power, v.Idle = 0, idleBeats
	for range 50 {
		v.Step(0)
	}
	if v.motion.Wait != migrationRest {
		t.Fatal("idle clock consumed the wait")
	}
	// Isolate the clock so local births cannot spend the test reserve.
	v.Power = 5
	for beat := 1; beat <= 60; beat++ {
		v.advanceMigration()
		if v.motion.Wait != 60-beat {
			t.Fatalf("unexpected wait at beat %d: %d", beat, v.motion.Wait)
		}
	}
	groups, _ := v.partition()
	v.prepareColonies(groups)
	v.seed(groups)
	if v.Migration().From == 0 {
		t.Fatal("the end of the rest period did not unlock seeding")
	}
}

func TestReadySatelliteExtendsTheRangeWithoutStealingAnExistingLaunch(t *testing.T) {
	v, _ := flightFixture(t)
	groups, _ := v.partition()
	v.prepareColonies(groups)
	var home, away *basin
	for _, g := range groups {
		if g.heart.Tile == at(0, 0) {
			home = g
		} else if g.heart.Tile == at(9, 0) {
			away = g
		}
	}
	// Both bodies have a pair. The newest can prepare a flight despite
	// the older parent's larger territory and full energy.
	away.colony = &colony{colonyState: colonyState{Arrived: v.Beat - 1}, hearts: 2}
	away.heart.Reserve = matureCapacity - 10
	if v.seedParent(groups, seedLevel) != away {
		t.Fatal("eligible daughter never takes a turn")
	}
	v.motion.Charge = home.heart.Tile
	if v.seedParent(groups, seedLevel) != home {
		t.Fatal("replaced a committed parent")
	}
	v.motion.Charge = 0
	away.colony.hearts--
	if v.seedParent(groups, seedLevel) != home {
		t.Fatal("risked an isolated founder")
	}
}

func TestSeedInspectionFollowsTheParentDecision(t *testing.T) {
	for _, tc := range []struct {
		want SeedBlock
		stop func(*Invasion, *basin)
	}{
		{SeedMaturity, func(_ *Invasion, g *basin) { g.heart.Mature = false }},
		{SeedCompanion, func(_ *Invasion, g *basin) { g.colony.hearts = 1 }},
		{SeedLocalBirth, func(_ *Invasion, g *basin) { g.heart.Nest = at(4, 0) }},
		{SeedLocalBirth, func(_ *Invasion, g *basin) { g.buds = []uint32{at(4, 0)} }},
		{SeedRecovery, func(v *Invasion, g *basin) { v.Cells[g.heart.Tile].Hit = v.Beat }},
		{SeedCover, func(v *Invasion, _ *basin) { delete(v.Cells, at(2, 0)) }},
		{SeedHelpers, func(v *Invasion, _ *basin) { v.Hearts[at(9, 0)].Wounded = v.Beat }},
	} {
		v, _ := flightFixture(t)
		v.Power, v.motion.Wait = 5, 0
		groups, _ := v.partition()
		v.prepareColonies(groups)
		id := at(0, 0)
		for _, g := range groups {
			if g.heart.Tile == id {
				tc.stop(v, g)
			} else {
				g.heart.Level = firstLevel
			}
		}
		v.seed(groups)
		if got := v.Tissue(id).SeedBlock; got != tc.want || v.SeedWindow().Charging != 0 || v.Migration().From != 0 {
			t.Fatalf("reported block %v, want %v", got, tc.want)
		}
		v.motion.Wait = retryRest
		v.seed(groups)
		// During a shared wait helper offers expire. A physical obstruction
		// remains visible even when the network is busy elsewhere.
		want := tc.want
		if want == SeedHelpers {
			want = SeedReady
		}
		if v.Tissue(id).SeedBlock != want || v.SeedWindow().Wait != retryRest {
			t.Fatal("incorrect local eligibility during a shared wait")
		}
	}
}

func TestMigrationRequiresAStableBodyAndCollectiveProtection(t *testing.T) {
	for _, tc := range []struct {
		name       string
		size, help int
		want       bool
	}{
		{"too small", matureSize - 1, matureCapacity, false}, {"missing one unit", 182, matureCapacity - 1, false}, {"full price", matureSize, matureCapacity, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, _ := flightFixture(t)
			v.Power, v.motion.Wait = 5, 0
			groups, _ := v.partition()
			v.prepareColonies(groups)
			for _, g := range groups {
				if g.heart.Tile == at(0, 0) {
					if len(g.cells) < tc.size {
						t.Fatalf("fixture supplies only %d", len(g.cells))
					}
					g.cells = g.cells[:tc.size]
				} else {
					g.heart.Level = aidLevel
				}
			}
			v.Hearts[at(9, 0)].Reserve = tc.help
			v.seed(groups)
			if launched := v.Migration().From != 0; launched != tc.want {
				t.Fatalf("launch %t", launched)
			}
			if v.Hearts[at(9, 0)].Reserve != tc.help {
				t.Fatal("charged a sponsor before arrival")
			}
		})
	}
}

func TestMigrationShootUpgradeAndRollback(t *testing.T) {
	v, g := flightFixture(t)
	f := takeOff(t, v)
	for range f.Remaining {
		v.Step(1)
	}
	home := v.motion.colonies[f.To]
	if !v.aim(home, f.To) || home.Shoot.Length != 6 {
		t.Fatal("no six-row shoot")
	}
	home.Shoot.Step = 2
	s := v.Checkpoint()
	if s.Motion.Colonies[1].Shoot != (shoot{}) || s.Motion.FirstShoots[f.To] != home.Shoot {
		t.Fatal("a rollback reader would see an unsupported path")
	}
	resumed, err := Restore(g, 8000, s)
	if err != nil || resumed.motion.colonies[f.To].Shoot != home.Shoot {
		t.Fatalf("lost a six-step order: %v", err)
	}
	bad := home.Shoot
	bad.Path[5] = f.From
	s.Motion.FirstShoots[f.To] = bad
	if _, err = Restore(g, 8000, s); !errors.Is(err, ErrCheckpoint) {
		t.Fatal("accepted a disconnected sixth step")
	}
	s.Motion.FirstShoots = nil
	if _, err = Restore(g, 8000, s); err != nil {
		t.Fatalf("missing optional path blocked recovery: %v", err)
	}
	old := home.Shoot
	old.Length, old.Path[5] = 5, 0
	for _, step := range []int{0, 2, 5} {
		old.Step = step
		s.Motion.Colonies[1].Shoot = old
		resumed, err = Restore(g, 8000, s)
		if err != nil {
			t.Fatal(err)
		}
		p := resumed.motion.colonies[f.To].Shoot
		if step == 0 && p.Length != 0 || step > 0 && p != old {
			t.Fatalf("wrong five-row order after upgrade at step %d: %+v", step, p)
		}
	}
}

func TestSeedCostAndAreaAreCommittedOnceAtLanding(t *testing.T) {
	for _, tc := range []struct {
		name        string
		power, size int
	}{
		{"three rings", 100, matureSize}, {"two rings", 75, compactSize}, {"operator below two rings", 10, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, _ := flightFixture(t)
			if err := v.Tune(Settings{Strength: tc.power}); err != nil {
				t.Fatal(err)
			}
			v.Power = 8
			v.motion.Wait = 0
			step := func() bool {
				groups, _ := v.partition()
				v.prepareColonies(groups)
				return v.seed(groups)
			}
			amount := func() int {
				var total int
				for _, h := range v.Hearts {
					total += h.Reserve
				}
				for _, cell := range v.Cells {
					total += cell.HP
				}
				return total
			}
			before, n := amount(), len(v.Cells)
			if step() || amount() != before {
				t.Fatal("early charge")
			}
			flight := v.Migration()
			if tc.size == 0 {
				if flight.From != 0 || v.motion.Charge != 0 {
					t.Fatal("saved for an impossible birth")
				}
				return
			}
			if flight.From == 0 || !v.Tissue(flight.From).Seeding {
				t.Fatal("missing launch")
			}
			v.motion.Flight.Remaining = 1
			v.event.windowLimit = n + tc.size - 1
			if !v.Migration().Held || step() || amount() != before || len(v.Cells) != n {
				t.Fatal("overspent the rolling limit")
			}
			v.event.windowLimit++
			if v.Migration().Held || !step() || amount() != before || len(v.Cells) != n+tc.size {
				t.Fatalf("expected a balanced purchase of %d tiles, got %+d energy and %d tiles", tc.size, amount()-before, len(v.Cells)-n)
			}
			if v.Hearts[flight.From].Reserve != 72 || v.Hearts[flight.To].Reserve != 108 || v.Tissue(flight.From).Seeding {
				t.Fatal("wrong parent or child energy")
			}
			for _, h := range v.Hearts {
				if h.Reserve < 72 {
					t.Fatal("a helper was drained below half")
				}
			}
			if step() || amount() != before {
				t.Fatal("a completed birth charged twice")
			}
		})
	}
}

func TestOldFlightIsCancelledWithoutMovingOrBillingItsParent(t *testing.T) {
	v, ground := flightFixture(t)
	f := takeOff(t, v)
	state := v.Checkpoint()
	if state.Motion.Flight != (Flight{}) || state.Motion.Seed != f {
		t.Fatal("a rollback reader could turn a seed into a move")
	}
	state.Motion.Flight, state.Motion.Seed = f, Flight{}
	state.Motion.Charge = 0
	state.Motion.Attempts = 0
	resumed, err := Restore(ground, 8000, state)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.motion.Wait != retryRest || resumed.Migration() != (Flight{}) || resumed.Hearts[f.From].Reserve != matureCapacity || resumed.Cells[f.To] != nil || len(resumed.Cells) != len(v.Cells) {
		t.Fatal("resumed an unfunded legacy move")
	}
}
