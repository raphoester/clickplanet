package organism

import (
	"errors"
	"reflect"
	"testing"
)

// A full plain with room for five rows of five adult cores, and an
// independent, unoccupied plain available across the ocean.
func divisionFixture(t *testing.T) (*Invasion, migrationField) {
	t.Helper()
	v, ground := flightFixture(t)
	clear(v.Cells)
	clear(v.Hearts)
	for id := range ground.links {
		if id < nextLand {
			v.Cells[id] = &Cell{HP: Armor, Hit: -2}
		}
	}
	for q := -14; q <= 14; q += 7 {
		for r := -14; r <= 14; r += 7 {
			h := v.addHeart(at(q, r), 110+q)
			h.Home, h.Mature = v.event.origin, true
			h.Level, h.Experience = broodLevel, 135
			v.markCore(h)
		}
	}
	leader := v.Hearts[v.event.origin]
	leader.Level, leader.Experience, leader.Reserve = seedLevel, 0, matureCapacity
	v.event.startCombat(len(v.Cells), len(v.Hearts))
	return v, ground
}

func launchDivision(t *testing.T, v *Invasion) Flight {
	t.Helper()
	f := takeOff(t, v)
	if w := v.SeedWindow(); w.MovingHearts != 10 || w.ColonyTiles != 190 || w.LandedFrom != 0 {
		t.Fatalf("wrong announced group: %+v", w)
	}
	return f
}

func smallSource(t *testing.T, size int) (*Invasion, migrationField) {
	t.Helper()
	v, ground := divisionFixture(t)
	for _, id := range v.Centres() {
		if id != v.event.origin && len(v.Hearts) > size {
			delete(v.Hearts, id)
			v.Cells[id].HP = Armor
			continue
		}
		h := v.Hearts[id]
		h.Level, h.Experience, h.Reserve = firstLevel, 0, matureReserve
	}
	v.Hearts[v.event.origin].Reserve++
	for _, c := range v.Cells {
		if v.Hearts[c.Core] == nil {
			c.Core, c.Source = 0, 0
		}
	}
	v.event.startCombat(len(v.Cells), len(v.Hearts))
	return v, ground
}

func TestSmallDivisionSurvivesRestartWithoutMintingHearts(t *testing.T) {
	v, ground := smallSource(t, 10)
	f := takeOff(t, v)
	if w := v.SeedWindow(); w.MovingHearts != 5 || w.ColonyTiles != 95 {
		t.Fatalf("wrong announced group: %+v", w)
	}
	save := v.Checkpoint()
	if save.Motion.SmallTransfer.Flight != f || save.Motion.Transfer != (savedTransfer{}) {
		t.Fatal("a small convoy must not be read as a full convoy by an older server")
	}
	restart, err := Restore(ground, 8000, save)
	if err != nil {
		t.Fatal(err)
	}
	save.Motion.SmallTransfer.Target[7] = f.To
	if _, err := Restore(ground, 8000, save); err == nil {
		t.Fatal("accepted a partial sixth core")
	}
	save.Motion.SmallTransfer = savedTransfer{}
	legacy, err := Restore(ground, 8000, save)
	if err != nil || legacy.Migration() != (Flight{}) || len(legacy.Hearts) != 10 {
		t.Fatalf("dropping a new order charged its source: %v", err)
	}
	for range f.Remaining {
		restart.WorldStep(1, 0)
		v.Step(1)
	}
	if w := restart.SeedWindow(); w.MovingHearts != 5 || w.ColonyTiles != 95 || w.LandedFrom != f.From {
		t.Fatalf("wrong landing: %+v", w)
	}
	if !reflect.DeepEqual(restart.Hearts, v.Hearts) || len(restart.Hearts) != 10 || restart.event.trend.Deaths != 0 {
		t.Fatal("restoring a convoy changed reserves or counted a move as a death")
	}
	var abroad, landed int
	for _, h := range restart.Hearts {
		if h.Home == f.To {
			abroad++
		}
	}
	for tile := range restart.Cells {
		if tile >= nextLand {
			landed++
		}
	}
	if abroad != 5 || landed != 95 {
		t.Fatalf("got %d hearts on %d tiles", abroad, landed)
	}
	after, err := Restore(ground, 8000, restart.Checkpoint())
	if err != nil || after.motion.division.Population != 10 || after.GroupRest() != divisionRest {
		t.Fatalf("lost the group clock or original population: %v", err)
	}
}

func TestSmallDivisionRechecksSourceAtLanding(t *testing.T) {
	v, _ := smallSource(t, 9)
	v.Step(1)
	if v.Migration() != (Flight{}) {
		t.Fatal("fewer than ten hearts cannot spare five")
	}
	v, _ = smallSource(t, 10)
	f := takeOff(t, v)
	for range f.Remaining - 1 {
		v.Step(1)
	}
	v.release(at(14, 14))
	v.Step(1)
	if len(v.Hearts) != 9 || v.Cells[f.To] != nil || v.GroupRest() != 0 || v.Migration() != (Flight{}) {
		t.Fatal("a weakened source still paid for a landing")
	}
}

type localField struct {
	migrationField
	last uint32
}

func (g *localField) Proximity(a, b uint32) float64 {
	if a == b || a <= g.last && b <= g.last {
		return 1
	}
	return 0
}

func TestDivisionUsesLocalConcentrationWithHysteresis(t *testing.T) {
	v, g := divisionFixture(t)
	local := &localField{migrationField: g}
	v.motion.ground = local
	groups, _ := v.partition()
	// All 25 hearts have the same ancestor and connected tissue. Only
	// hearts inside one 800 km neighbourhood count towards crowding.
	for _, step := range []struct {
		near int
		want bool
	}{{17, false}, {18, true}, {15, true}, {14, false}} {
		local.last = groups[step.near-1].heart.Tile
		if got := v.crowdedBody(groups) != nil; got != step.want {
			t.Fatalf("%d nearby, got %t", step.near, got)
		}
	}
	if v.divisionSource(groups) == nil {
		t.Fatal("a single connected body still holds all the territory")
	}
}

func TestTerritoryAgeWithHysteresis(t *testing.T) {
	v, _ := divisionFixture(t)
	v.Beat = oldGround
	ids := sorted(v.Cells)
	fifth, tenth := len(ids)/5, len(ids)/10
	for _, step := range []struct {
		old  int
		want bool
	}{{fifth, false}, {fifth + 1, true}, {tenth + 1, true}, {tenth, false}} {
		for i, id := range ids {
			v.Cells[id].Born = 1
			if i < step.old {
				v.Cells[id].Born = 0
			}
		}
		groups, _ := v.partition()
		v.excessBody(groups)
		if got := v.motion.division.Stale; got != step.want {
			t.Fatalf("%d old tiles, got %t", step.old, got)
		}
	}
}

func TestDivisionCannotCutItsOwnBody(t *testing.T) {
	v, _ := divisionFixture(t)
	// This core is the only link across a canyon. Both sides currently
	// have supply, even though taking the core would split them.
	for r := -18; r <= 18; r++ {
		if r < 0 || r > 2 {
			delete(v.Cells, at(5, r))
		}
	}
	v.Hearts[at(7, 0)].Reserve = matureCapacity
	groups, _ := v.partition()
	v.prepareColonies(groups)
	v.motion.Charge = v.event.origin
	source := v.divisionSource(groups)
	if len(source) != 25 {
		t.Fatal("source should still be connected")
	}
	var leader *basin
	for _, g := range source {
		if g.heart.Tile == v.motion.Charge {
			leader = g
		}
		if g.heart.Tile == at(7, 0) {
			if _, eligible := v.parcel(g); !eligible {
				t.Fatal("expected an intact core at the crossing")
			}
		}
	}
	if v.passengers(source, leader, divisionHearts) != nil {
		t.Fatal("withdrew the sole remaining connection")
	}
}

func TestDivisionRecoveryStillAllowsAnOrdinaryBirth(t *testing.T) {
	v, _ := divisionFixture(t)
	v.motion.division = division{Population: 178, Site: v.event.origin, Rest: divisionRest}
	f := takeOff(t, v)
	if w := v.SeedWindow(); w.MovingHearts != 0 || w.ColonyTiles != matureSize {
		t.Fatalf("expected a paid birth during group recovery: %+v", w)
	}
	for range f.Remaining {
		v.Step(2)
	}
	if len(v.Hearts) != 26 || v.Hearts[f.To] == nil || v.Hearts[f.To].Reserve != seedEnergy+seedAid {
		t.Fatal("the lost heart could not be replaced")
	}
	if v.GroupRest() != divisionRest-1-f.Remaining {
		t.Fatal("birth reset the group clock")
	}
}

func TestDivisionAfterLossesNeedsNeitherASeedParentNorBirthFunding(t *testing.T) {
	v, ground := divisionFixture(t)
	for _, h := range v.Hearts {
		h.Level, h.Reserve = firstLevel, matureReserve
	}
	v.Hearts[v.event.origin].Reserve++
	v.motion.division = division{Population: 178, Site: v.event.origin, Rest: 2}
	restart, err := Restore(ground, 8000, v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	restart.Step(1)
	if restart.Migration() != (Flight{}) || restart.GroupRest() != 1 {
		t.Fatal("moved before the last recovery beat")
	}
	f := launchDivision(t, restart)
	if h := restart.Hearts[f.From]; h.Level != firstLevel || h.Reserve >= matureCapacity {
		t.Fatal("promoted or refilled a heart to authorize a transfer")
	}
	restart, err = Restore(ground, 8000, restart.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	for range f.Remaining {
		restart.Step(1)
	}
	if w := restart.SeedWindow(); w.LandedFrom != f.From || w.MovingHearts != 10 ||
		len(restart.Hearts) != 25 || restart.GroupRest() != divisionRest {
		t.Fatalf("failed to move a real group after a restart: %+v", w)
	}
}

func TestDivisionDoesNotBypassTheLevelOfAPaidBirth(t *testing.T) {
	v, ground := divisionFixture(t)
	for _, h := range v.Hearts {
		h.Level = aidLevel
	}
	// One full spore fits, ten connected cores do not.
	for id := range ground.links {
		if id >= nextLand {
			ground.blocked.Add(id)
		}
	}
	disk, _ := v.disk(at(0, 0) + nextLand)
	for _, id := range disk {
		ground.blocked.Delete(id)
	}
	v.Step(1)
	if v.Migration() != (Flight{}) || v.motion.Charge != 0 || v.motion.division.Retry == 0 {
		t.Fatal("a failed transfer must not let a level-four heart seed")
	}
	v.Hearts[v.event.origin].Level = seedLevel
	takeOff(t, v)
	if v.motion.division.travelling() {
		t.Fatal("expected a normal birth during the group search backoff")
	}
}

func TestDivisionHonoursAnExistingSporeAndAChargingHeartCannotBlockAMove(t *testing.T) {
	v, _ := divisionFixture(t)
	v.motion.division.Retry = 2
	f := takeOff(t, v)
	for range f.Remaining {
		v.Step(2)
	}
	if w := v.SeedWindow(); w.MovingHearts != 0 || w.LandedFrom != f.From || len(v.Hearts) != 26 {
		t.Fatal("a group displaced a confirmed birth")
	}
	v, _ = divisionFixture(t)
	v.motion.Wait, v.motion.Charge = 0, v.event.origin
	v.Hearts[v.event.origin].Reserve = 50
	v.Step(2)
	if w := v.SeedWindow(); w.MovingHearts != divisionHearts || w.Charging != v.Migration().From {
		t.Fatalf("waited for an uncommitted spore to fill up: %+v", w)
	}
}

func TestDivisionRestoresEarlierSponsoredConvoy(t *testing.T) {
	v, ground := divisionFixture(t)
	f := launchDivision(t, v)
	old := v.Checkpoint()
	m := old.Motion
	m.Convoy, m.Division.Target, m.Charge = m.Transfer.Flight, m.Transfer.Target, f.From
	m.Transfer = savedTransfer{}
	restart, err := Restore(ground, 8000, old)
	if err != nil {
		t.Fatal(err)
	}
	for range f.Remaining {
		restart.Step(1)
	}
	if w := restart.SeedWindow(); w.LandedFrom != f.From || w.MovingHearts != divisionHearts || len(restart.Hearts) != 25 {
		t.Fatalf("lost an older order on upgrade: %+v", w)
	}
}

func TestDivisionTriesAnotherRegionAfterLosingTheLastGroup(t *testing.T) {
	first, other := at(-9, 0)+nextLand, at(9, 0)+nextLand
	for _, step := range []struct {
		lost, blocked bool
		want          uint32
	}{{false, false, first}, {true, false, other}, {true, true, first}} {
		v, ground := divisionFixture(t)
		v.motion.ground = twoDestinations{ground}
		if step.lost {
			v.motion.division = division{Population: len(v.Hearts), Site: first}
		}
		if step.blocked {
			ground.blocked.Add(other)
		}
		v.Step(2)
		if to := v.Migration().To; to != step.want || !v.motion.division.travelling() {
			t.Fatalf("lost=%t blocked=%t: expected a group at %d, got %d", step.lost, step.blocked, step.want, to)
		}
	}
}

type spacedDestinations struct {
	twoDestinations
	proximity float64
}

func (g spacedDestinations) Proximity(a, b uint32) float64 {
	if a < nextLand && b == at(-9, 0)+nextLand {
		return g.proximity
	}
	return g.twoDestinations.Proximity(a, b)
}

func TestDivisionRanksDistanceFromLivingHearts(t *testing.T) {
	first, other := at(-9, 0)+nextLand, at(9, 0)+nextLand
	for _, step := range []struct {
		proximity float64
		blockFar  bool
		want      uint32
	}{{.995, false, other}, {.995, true, first}, {.9999, true, 0}} {
		v, ground := divisionFixture(t)
		v.motion.ground = spacedDestinations{twoDestinations{ground}, step.proximity}
		if step.blockFar {
			ground.blocked.Add(other)
		}
		v.Step(2)
		if to := v.Migration().To; to != step.want || v.motion.division.travelling() != (step.want != 0) {
			t.Fatalf("proximity=%f blocked=%t: expected group at %d, got %d", step.proximity, step.blockFar, step.want, to)
		}
	}
}

func TestDivisionDoesNotPullAWoundedCoreOutOfBattle(t *testing.T) {
	v, _ := divisionFixture(t)
	f := launchDivision(t, v)
	for range f.Remaining - 1 {
		v.Step(2)
	}
	// A prime candidate loses a lobe on the last beat. Replace it
	// from the rest of the body instead of transporting the damage.
	id := at(14, 0)
	wounded := v.Hearts[id]
	v.Enclose(id + 1)
	v.Step(2)
	if v.Hearts[id] != wounded || v.Cells[id+1] == nil || v.Cells[id+1].HP == Armor {
		t.Fatal("a damaged core escaped or was repaired by the transfer")
	}
	if w := v.SeedWindow(); w.MovingHearts != 10 || w.LandedFrom != f.From {
		t.Fatal("could not replace a single damaged passenger")
	}
}

func TestDivisionVacancyExpiresIndependentlyOfRecovery(t *testing.T) {
	d := division{Rest: divisionRest, Vacated: map[uint32]int{1: vacancyBeats, 2: vacancyBeats + 1}}
	d.advance(vacancyBeats, false)
	if len(d.Vacated) != 1 || d.Vacated[2] == 0 || d.Rest != divisionRest {
		t.Fatal("vacancy should expire even while launches are on hold")
	}
	d.advance(vacancyBeats+1, true)
	if len(d.Vacated) != 0 || d.Rest != divisionRest-1 {
		t.Fatal("did not resume recovery")
	}
}

func TestDivisionMovesTenRealCoresInOneBeat(t *testing.T) {
	v, _ := divisionFixture(t)
	area, hearts := len(v.Cells), len(v.Hearts)
	f := launchDivision(t, v)
	for range f.Remaining - 1 {
		v.Step(2)
		if len(v.Cells) != area || len(v.Hearts) != hearts || v.Cells[f.To] != nil || len(v.motion.division.Vacated) != 0 {
			t.Fatal("moved before the announced arrival")
		}
	}
	before := make(map[uint32]Heart)
	for id, h := range v.Hearts {
		before[id] = *h
	}
	// Isolate the commit from ordinary income and spending on the same beat.
	v.Beat++
	groups, _ := v.partition()
	v.prepareColonies(groups)
	v.event.windowLimit = len(v.Cells)
	if v.Migration().Held || !v.seed(groups) {
		t.Fatal("a neutral transfer needs no net growth allowance")
	}
	if len(v.Cells) != area || len(v.Hearts) != hearts || len(v.fallen) != 0 || len(v.motion.division.Vacated) != 190 {
		t.Fatalf("transfer changed area or population: %d / %d", len(v.Cells), len(v.Hearts))
	}
	if w := v.SeedWindow(); w.LandedFrom != f.From || w.MovingHearts != 10 || w.ColonyTiles != 190 || v.Migration() != (Flight{}) {
		t.Fatalf("wrong confirmation: %+v", w)
	}
	moved := 0
	for id, h := range v.Hearts {
		if id < nextLand {
			if *h != before[id] {
				t.Fatalf("debited bystander %d", id)
			}
			continue
		}
		moved++
		old := before[h.From]
		if h.Tile != id || h.Moved != v.Beat || h.Home != f.To || h.From == f.From || h.Reserve != old.Reserve || h.Credit != old.Credit ||
			h.Level != old.Level || h.Experience != old.Experience || !h.Mature || v.Hearts[h.From] != nil || !v.inTransit(h) {
			t.Fatalf("lost or minted heart state: %+v -> %+v", old, h)
		}
		oldDisk, _ := v.disk(h.From)
		disk, _ := v.disk(id)
		for j, x := range disk[:compactSize] {
			c := v.Cells[x]
			if c == nil || c.Source != id || c.Core != id || c.Born != v.Beat || j > 0 && c.HP != Armor || j == 0 && c.HP != 0 ||
				v.Cells[oldDisk[j]] != nil || v.Freed[oldDisk[j]] != v.Beat {
				t.Fatalf("wrong tissue at %d: %+v", x, c)
			}
		}
	}
	if moved != 10 || v.motion.division.Population != hearts {
		t.Fatalf("moved %d, recorded %d hearts", moved, v.motion.division.Population)
	}
	groups, fragments := v.partition()
	v.prepareColonies(groups)
	if len(fragments) != 0 || len(v.Colonies()) != 2 || v.motion.colonies[f.To].hearts != 10 || v.motion.colonies[f.To].size != 190 {
		t.Fatalf("split the wrong group: %+v, %d fragments", v.Colonies(), len(fragments))
	}
	v.Step(3)
	if w := v.SeedWindow(); w.LandedFrom != 0 || w.MovingHearts != 0 || w.ColonyTiles != matureSize {
		t.Fatalf("replayed arrival: %+v", w)
	}
}

func TestDivisionRechecksBothEndsWithoutAnyPartialMove(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Invasion, migrationField, Flight)
	}{
		{"late shield on last parcel", func(v *Invasion, g migrationField, _ Flight) {
			disk, _ := v.disk(v.motion.division.Target[9])
			g.blocked.Add(disk[18])
		}},
		{"sponsor attacked", func(v *Invasion, _ migrationField, f Flight) { v.Enclose(f.From + 1) }},
		{"not enough quiet donors", func(v *Invasion, _ migrationField, f Flight) {
			for id, h := range v.Hearts {
				if id != f.From {
					h.Wounded = v.Beat
				}
			}
		}},
		{"leader lost cover", func(v *Invasion, _ migrationField, f Flight) { delete(v.Cells, f.From+1) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			v, g := divisionFixture(t)
			f := launchDivision(t, v)
			for range f.Remaining - 1 {
				v.Step(1)
			}
			test.change(v, g, f)
			v.Step(1)
			if v.Migration() != (Flight{}) || v.SeedWindow().MovingHearts != 0 || v.SeedWindow().LandedFrom != 0 ||
				len(v.motion.division.Vacated) != 0 || v.motion.division.Rest != 0 || len(v.Hearts) != 25 {
				t.Fatal("retained or charged cancelled transfer")
			}
			for id := range v.Cells {
				if id >= nextLand {
					t.Fatal("landed a partial group")
				}
			}
		})
	}
}

func TestDivisionRestoresFlightAndRecovery(t *testing.T) {
	v, g := divisionFixture(t)
	f := launchDivision(t, v)
	v.Step(1)
	saved := v.Checkpoint()
	if saved.Motion.Seed != (Flight{}) || saved.Motion.Convoy != (Flight{}) || saved.Motion.Charge != 0 ||
		saved.Motion.Division.travelling() || saved.Motion.Transfer.Flight != v.Migration() {
		t.Fatal("a rollback must see neither an order nor a charge")
	}
	restart, err := Restore(g, 8000, saved)
	if err != nil {
		t.Fatal(err)
	}
	for range f.Remaining - 1 {
		v.Step(3)
		restart.Step(3)
	}
	if v.Hearts[f.To] == nil || !reflect.DeepEqual(restart.Hearts, v.Hearts) || !reflect.DeepEqual(restart.Cells, v.Cells) {
		t.Fatal("restart changed the group or landing")
	}
	saved = v.Checkpoint()
	restart, err = Restore(g, 8000, saved)
	if err != nil {
		t.Fatal(err)
	}
	d := &restart.motion.division
	if d.Rest != divisionRest || d.Population != 25 || len(d.Vacated) != divisionArea || !d.Crowded {
		t.Fatalf("lost recovery: %d / %d / %d", d.Rest, d.Population, len(d.Vacated))
	}
	h := restart.Hearts[f.To]
	if restart.growthReserve(h) != 72 || restart.growthReserve(restart.Hearts[f.From]) != 36 {
		t.Fatal("wrong temporary energy reserve")
	}
	s := restart.event.settings
	s.Paused = true
	if err := restart.Tune(s); err != nil {
		t.Fatal(err)
	}
	restart.Step(4)
	if d.Rest != divisionRest {
		t.Fatal("paused time spent recovery")
	}
	s.Paused = false
	if err := restart.Tune(s); err != nil {
		t.Fatal(err)
	}
	for range landingBuffer - 1 {
		restart.Step(4)
	}
	if restart.growthReserve(h) != 72 || d.ready(25) {
		t.Fatal("ended settlement early")
	}
	restart.Step(4)
	if restart.growthReserve(h) != 36 || d.ready(25) {
		t.Fatal("energy buffer and transfer clocks are independent")
	}
	for range divisionRest - landingBuffer {
		restart.Step(4)
	}
	if !d.ready(10) || d.ready(9) {
		t.Fatal("only the current source size should matter once the clock clears")
	}
	if len(d.Vacated) != 190 {
		t.Fatal("autonomous growth immediately refilled the old cores")
	}
	for id := range d.Vacated {
		if restart.Cells[id] != nil || restart.site(id) != Protected {
			t.Fatal("lost departure vacancy")
		}
		if restart.ReplayAdvance(id) {
			if _, ok := d.Vacated[id]; ok || len(saved.Motion.Division.Vacated) != 190 {
				t.Fatal("supporter did not reclaim a vacated tile independently")
			}
			return
		}
	}
	t.Fatal("no old edge was accessible to supporters")
}

func TestDivisionCheckpointRejectsImpossibleOrders(t *testing.T) {
	v, g := divisionFixture(t)
	launchDivision(t, v)
	for _, corrupt := range []func(*savedMigration){
		func(m *savedMigration) { m.Transfer.Flight = Flight{} },
		func(m *savedMigration) { m.Transfer.Target = formation{} },
		func(m *savedMigration) { m.Convoy = m.Transfer.Flight },
		func(m *savedMigration) { m.Seed = m.Transfer.Flight },
		func(m *savedMigration) { m.Charge = m.Transfer.Flight.From },
		func(m *savedMigration) { m.Transfer.Target[9] = m.Transfer.Target[1] },
		func(m *savedMigration) { m.Transfer.Target[9] = 9000 },
		func(m *savedMigration) { m.Division.Retry = 1 },
		func(m *savedMigration) { m.Division.Rest = divisionRest + 1 },
		func(m *savedMigration) { m.Division.Population = -1 },
		func(m *savedMigration) { m.Division.Vacated = map[uint32]int{0: v.Beat + 1} },
	} {
		s := v.Checkpoint()
		corrupt(s.Motion)
		if _, err := Restore(g, 8000, s); !errors.Is(err, ErrCheckpoint) {
			t.Fatalf("accepted invalid order: %v", err)
		}
	}
}
