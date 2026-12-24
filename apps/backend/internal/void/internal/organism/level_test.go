package organism

import (
	"errors"
	"testing"
)

func TestHeartLevelsOnlyAccrueOnActiveSuppliedBeats(t *testing.T) {
	v, _ := flightFixture(t)
	h := v.Hearts[at(0, 0)]
	h.Level = firstLevel
	v.Power = 1
	cells := make([]uint32, nurserySize*2)
	groups := []*basin{{heart: h}}
	advance := func(n int) {
		groups[0].cells = cells[:n]
		v.advanceLevels(groups)
	}
	v.Beat = OpeningBeats + CounterBeats
	advance(nurserySize)
	v.Beat++
	v.Power = 0
	advance(nurserySize)
	v.Power = 1
	v.event.settings.Contain = true
	advance(nurserySize)
	v.event.settings.Contain, v.event.settings.Paused = false, true
	advance(nurserySize)
	v.event.settings.Paused = false
	h.Reserve = 0
	advance(nurserySize)
	if h.Experience != 0 {
		t.Fatal("opening, idle, contained, paused or spent heart aged")
	}
	h.Reserve = 110
	previous := 0
	for level := firstLevel; level < seedLevel; level++ {
		floor, cost := nextLevel(level)
		if floor <= previous || floor > nurserySize || cost < 20 {
			t.Fatalf("invalid level %d", level)
		}
		previous = floor
		h.Experience = 0
		advance(floor)
		if h.Experience != floor {
			t.Fatal("growth should start upon reaching the threshold")
		}
		larger := min(nurserySize, floor+5)
		advance(larger)
		if h.Experience != 2*floor {
			t.Fatal("extra tiles should give a safety margin without changing the clock")
		}
		advance(len(cells))
		if h.Experience != 3*floor {
			t.Fatal("large territories should have the same countdown")
		}
		h.Experience = cost / 2
		before := v.Tissue(h.Tile)
		if int(before.Level) != level || int(before.NextLevelTiles) != floor || before.LevelProgress != 50 || before.LevelHeld ||
			int(before.NextLevelBeats) != (cost/2+floor-1)/floor {
			t.Fatal(before)
		}
		if v.Tissue(at(0, 1)).Development != (Development{}) {
			t.Fatal("an ordinary lobe acquired a level")
		}
		advance(floor - 1)
		advance(1)
		if h.Experience != cost/2 || v.Tissue(h.Tile) != before {
			t.Fatal("lost progress after a supply cut")
		}
		h.Experience = cost - 1
		advance(floor)
		if h.Level != level+1 || h.Experience != 0 || h.Reserve != 110 || h.Capacity() != matureCapacity {
			t.Fatalf("promotion changed energy or skipped a level: %+v", h)
		}
	}
	advance(len(cells))
	if got := v.Tissue(h.Tile).Development; got != (Development{Level: seedLevel}) || h.Experience != 0 {
		t.Fatal(got)
	}
}

func TestNextLevelCountdownNeedsTerritoryOnly(t *testing.T) {
	v, _ := flightFixture(t)
	h := v.Hearts[at(0, 0)]
	h.Level, h.Reserve, h.Experience = aidLevel, 54, 3000
	v.Beat, v.Power = OpeningBeats+CounterBeats+1, 1
	g := &basin{heart: h, cells: make([]uint32, 195)}
	advance := func(n int) Development {
		g.cells = g.cells[:n]
		v.advanceLevels([]*basin{g})
		return v.Tissue(h.Tile).Development
	}
	if d := advance(177); d.NextLevelBeats != 150 || d.LevelProgress != 10 || d.NextLevelTiles != 180 {
		t.Fatal(d)
	}
	if d := advance(180); d.NextLevelBeats != 149 {
		t.Fatal(d)
	}
	v.Power = 0
	if d := advance(195); d.NextLevelBeats != 149 || !d.LevelHeld {
		t.Fatal(d)
	}
	v.Power = 1
	if d := advance(179); d.NextLevelBeats != 149 || d.LevelHeld {
		t.Fatal(d)
	}
	for remaining := 148; remaining > 0; remaining-- {
		if d := advance(195); int(d.NextLevelBeats) != remaining || d.Level != aidLevel {
			t.Fatal(d)
		}
	}
	if d := advance(180); d != (Development{Level: seedLevel}) || h.Reserve != 54 {
		t.Fatalf("time alone should unlock the next ability: %+v", d)
	}
}

func TestHeartLevelGatesBirthAndOnlyTheNewHeartStartsOver(t *testing.T) {
	v := forkedColony(t)
	h := v.Hearts[at(0, 0)]
	h.Level = firstLevel
	site := at(4, 0)
	if !v.enter(at(7, 0), &Cell{HP: Armor, Source: h.Tile, Born: v.Beat}, h) {
		t.Fatal("missing site")
	}
	groups, _ := v.partition()
	v.prepareColonies(groups)
	v.planNurseries(groups)
	if h.Nest != 0 || v.Tissue(site).Nursery {
		t.Fatal("level 1 marked a nursery")
	}
	// This footprint fits a pair but is smaller than the territory needed
	// to earn the ability. A veteran that lost land can still use it.
	h.Level = broodLevel
	v.Step(7)
	if h.Level != broodLevel || h.Nest != site || !v.Tissue(site).Nursery {
		t.Fatal("level 2 did not reserve the sheltered site")
	}
	h.Reserve = matureCapacity
	for i := 0; i < 30 && v.Hearts[site] == nil; i++ {
		v.Step(7)
	}
	if baby := v.Hearts[site]; baby == nil || baby.Level != firstLevel || baby.Experience != 0 || h.Level != broodLevel {
		t.Fatalf("bad local birth: %+v", baby)
	}
}

func TestHeartLevelGatesSeaSpending(t *testing.T) {
	_, v, root := banks(t, 3, true)
	v.event = &event{origin: root, single: true, settings: DefaultSettings(), windowLimit: 500}
	h := v.Hearts[root]
	v.Power = 1
	v.Beat = OpeningBeats + CounterBeats + 1
	h.Reserve = matureCapacity
	groups, _ := v.partition()
	h.Level = broodLevel
	if v.arm(groups[0]) != 0 || len(v.Filaments()) != 0 || h.Reserve != matureCapacity {
		t.Fatal("a junior bought a sea crossing")
	}
	h.Level = seaLevel
	h.Reserve = v.growthReserve(h) + Armor
	if v.arm(groups[0]) != 1 || h.Reserve != v.growthReserve(h) || !v.moreBuds(v.sea.tides[0]) {
		t.Fatal("level 3 failed to arm an eligible passage")
	}
	// A neighbouring heart inherits this coast. Its lower level must
	// neither refund the paid strand nor keep it waiting for more buds.
	junior := v.addHeart(at(3, -2), youngCapacity/2)
	for id, c := range v.Cells {
		if id != root {
			c.Source = junior.Tile
		}
	}
	v.dispatch()
	if tips := v.Filaments(); len(tips) != 1 || tips[0].Remaining != ChargeBeats+TravelBeats {
		t.Fatalf("younger neighbour stalled or cancelled the paid crossing: %+v", tips)
	}
}

func TestHeartLevelStrengthensAidWithoutCreatingEnergy(t *testing.T) {
	for level := firstLevel; level <= seedLevel; level++ {
		v, _ := flightFixture(t)
		v.Power = 8
		g := aidLine(v, 144, 30)
		donor, recipient := g[0], g[1]
		donor.heart.Level = level
		v.circulate(g, 3)
		bonus := 1
		if level >= aidLevel {
			bonus = 2
		}
		if recipient.heart.Reserve != 30+bonus || donor.heart.Reserve != 144-bonus ||
			recipient.heart.AidFrom != donor.heart.Tile || int(recipient.heart.Aid) != bonus {
			t.Fatalf("bad transfer at level %d", level)
		}
	}
}

func TestHeartLevelFinishesBeforeAnySporeUsesSponsors(t *testing.T) {
	v, g := flightFixture(t)
	parent := v.Hearts[at(0, 0)]
	for _, h := range v.Hearts {
		h.Level = broodLevel
	}
	parent.Level = aidLevel
	v.Step(1)
	if parent.Nest != 0 || v.motion.Charge != 0 || v.Migration().From != 0 || parent.Experience <= 0 {
		t.Fatal("split the candidate or charged prematurely")
	}
	// The other two hearts remained free to spend their own reserves on
	// growth. Refill them so only the last XP point stands in the way.
	for _, h := range v.Hearts {
		h.Reserve = matureCapacity
	}
	_, cost := nextLevel(aidLevel)
	parent.Experience = cost - 1
	resumed, err := Restore(g, 8000, v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Hearts[parent.Tile].Experience != cost-1 {
		t.Fatal("lost unrounded progress")
	}
	for _, run := range []*Invasion{v, resumed} {
		f := takeOff(t, run)
		for range f.Remaining {
			run.Step(1)
		}
		newborn := run.Hearts[f.To]
		if newborn == nil || newborn.Level != firstLevel || newborn.Experience != 0 || run.Hearts[f.From].Level != seedLevel {
			t.Fatal("remote birth copied or erased an earned level")
		}
	}
}

func TestHeartLevelCheckpointCompatibility(t *testing.T) {
	v, ground := flightFixture(t)
	f := takeOff(t, v)
	old := v.Checkpoint()
	for i := range old.Hearts {
		old.Hearts[i].Level = 0
	}
	resumed, err := Restore(ground, 8000, old)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Migration() != f || resumed.Hearts[f.From].Level != seedLevel || resumed.Hearts[at(9, 0)].Level != broodLevel {
		t.Fatal("legacy upgrade granted every adult a spore or discarded a pending flight")
	}
	_, cost := nextLevel(firstLevel)
	for _, bad := range [][2]int{{0, 1}, {-1, 0}, {6, 0}, {firstLevel, -1}, {firstLevel, cost}, {seedLevel, 1}} {
		snapshot := v.Checkpoint()
		snapshot.Hearts[0].Level, snapshot.Hearts[0].Experience = bad[0], bad[1]
		if _, err := Restore(ground, 8000, snapshot); !errors.Is(err, ErrCheckpoint) {
			t.Fatalf("restored invalid development %v", bad)
		}
	}
	snapshot := v.Checkpoint()
	for i := range snapshot.Hearts {
		if snapshot.Hearts[i].Tile == f.From {
			snapshot.Hearts[i].Level = aidLevel
		}
	}
	if _, err := Restore(ground, 8000, snapshot); !errors.Is(err, ErrCheckpoint) {
		t.Fatal("restored a level 4 spore")
	}
}
