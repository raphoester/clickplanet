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

func (f migrationField) LandingSites(from, _ uint32) []uint32 {
	if from < nextLand {
		return []uint32{at(0, 0) + nextLand}
	}
	return nil
}

func (f migrationField) LandingSite(id uint32) Site { return f.Site(id) }

// Two disjoint plains. A mature interior donor and a nearby companion can
// support the original land. A full flight requires no paid expansion.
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
	origin, other := at(0, 0), at(8, 0)
	v, err := Start(g, OutbreakRules(), origin, other)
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
		h.Home, h.Mature = origin, true
		v.markCore(h)
	}
	v.Hearts[origin].Reserve, v.Hearts[origin].Credit = 99, 0.625
	v.Beat = OpeningBeats + CounterBeats + 1
	v.event = &event{origin: origin, single: true, settings: DefaultSettings()}
	v.event.startCombat(len(v.Cells), 2)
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

func TestMigrationMovesOneHeartAndThreeRingsExactlyOnce(t *testing.T) {
	v, _ := flightFixture(t)
	size := len(v.Cells)
	h := v.Hearts[at(0, 0)]
	f := takeOff(t, v)
	for left := f.Remaining; left > 0; left-- {
		if v.Migration().Remaining != left || v.Hearts[f.From] != h || v.Cells[f.To] != nil || len(v.Cells) != size {
			t.Fatalf("partial transfer with %d beats remaining", left)
		}
		v.Step(1)
	}
	if v.Migration() != (Flight{}) || v.Hearts[f.To] != h || len(v.Hearts) != 2 || len(v.Cells) != size ||
		!h.Mature || h.Reserve != 99 || h.Credit != 0.625 || h.Home != f.To || h.Tile != f.To || v.motion.Wait != migrationRest {
		t.Fatalf("changed heart, energy or area on landing: %+v area=%d", h, len(v.Cells))
	}
	dst, _ := v.disk(f.To)
	src, _ := v.disk(f.From)
	for i, id := range dst {
		c := v.Cells[id]
		if c == nil || c.Source != f.To || c.Born != v.Beat || v.Cells[src[i]] != nil || v.Freed[src[i]] != v.Beat ||
			(i != 0 && c.HP != Armor) || (c.Core == f.To) != (i < 19) {
			t.Fatalf("moved ring %d incorrectly: %+v", i, c)
		}
	}
	if !v.Exposed(dst[36]) || v.Exposed(f.To) || v.Erupting() {
		t.Fatal("a migration changed the normal attack rules")
	}
	if got := v.Colonies(); !reflect.DeepEqual(got, []Colony{{f.From, 1, "advancing"}, {f.To, 1, "settling"}}) {
		t.Fatalf("premature handover: %+v", got)
	}
	v.Step(1)
	if len(v.Cells) <= size || h.Reserve >= 99 {
		t.Fatal("the new front never paid for growth")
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
	if v.Migration() != (Flight{}) || v.Hearts[f.From] == nil || v.Hearts[f.To] != nil {
		t.Fatal("emergency defence did not cancel the migration")
	}
}

func TestMigrationNeverEscapesASiegeOrStealsProtectedLand(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Invasion, migrationField, Flight)
	}{
		{"strike on collecting ring", func(v *Invasion, _ migrationField, f Flight) { v.Enclose(f.From + 3) }},
		{"direct hit", func(v *Invasion, _ migrationField, f Flight) { v.Enclose(f.From) }},
		{"shield on arrival", func(_ *Invasion, g migrationField, f Flight) { g.blocked.Add(f.To + 3) }},
		{"last companion lost", func(v *Invasion, _ migrationField, _ Flight) { v.release(at(8, 0)) }},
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

func TestMigrationRejectsOrphanedBranchAndOccupiedCargo(t *testing.T) {
	v, _ := flightFixture(t)
	h := v.Hearts[at(0, 0)]
	tiles := v.cargo(h)
	if len(tiles) != matureSize || !v.safeDeparture(h, tiles) {
		t.Fatal("fixture cannot travel")
	}
	v.Cells[at(2, 0)].Investment = 1
	if v.cargo(h) != nil {
		t.Fatal("moved an embryo")
	}
	// Leave exactly one route from the outside of the disk into the
	// western branch. It would die if the centre moved away.
	for _, id := range v.ground.Neighbours(at(-4, 0)) {
		if id != at(-3, 0) {
			delete(v.Cells, id)
		}
	}
	if v.safeDeparture(h, tiles) {
		t.Fatal("abandoned an attached fragment")
	}
}

func TestMigrationCheckpointGuardsAndLegacySaves(t *testing.T) {
	v, g := flightFixture(t)
	f := takeOff(t, v)
	for _, mutate := range []func(*Checkpoint){
		func(s *Checkpoint) { s.Motion.Flight.To = f.From },
		func(s *Checkpoint) { s.Motion.Flight.Remaining = -1 },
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
		want := min(wait, 120)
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

func TestMigrationCountsThreeActiveMinutes(t *testing.T) {
	v, _ := flightFixture(t)
	v.motion.Wait = migrationRest
	v.Power, v.Idle = 0, idleBeats
	for range 50 {
		v.Step(0)
	}
	if v.motion.Wait != migrationRest {
		t.Fatal("idle clock consumed the wait")
	}
	for beat := 1; beat <= 120; beat++ {
		v.Step(5)
		if flying := v.Migration().From != 0; flying != (beat == 120) {
			t.Fatalf("unexpected departure state at beat %d: %+v", beat, v.Migration())
		}
	}
}

func TestMigrationLeavesEnoughTissueForAnotherBrood(t *testing.T) {
	for _, remaining := range []int{74, 75} {
		v, g := flightFixture(t)
		origin, other := at(0, 0), at(8, 0)
		disk, _ := v.disk(origin)
		keep, _ := routes(g, []uint32{other}, 5)
		clear(v.Cells)
		for _, id := range disk {
			v.Cells[id] = &Cell{HP: Armor}
		}
		for _, id := range keep {
			if len(v.Cells) == matureSize+remaining {
				break
			}
			v.Cells[id] = &Cell{HP: Armor}
		}
		for _, h := range v.Hearts {
			v.Cells[h.Tile].HP = 0
			v.markCore(h)
		}
		v.Hearts[other].Reserve = 5
		v.Power, v.motion.Wait = 5, 0
		groups, fragments := v.partition()
		if len(fragments) != 0 || !v.safeDeparture(v.Hearts[origin], disk[:]) {
			t.Fatal("broken departure fixture")
		}
		v.prepareColonies(groups)
		if launched := v.Migration().From == origin; launched != (remaining == 75) {
			t.Fatalf("departure with %d tiles left: %v", remaining, launched)
		}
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
