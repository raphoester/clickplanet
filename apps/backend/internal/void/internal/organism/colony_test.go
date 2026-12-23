package organism

import (
	"slices"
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
		if v.motion.colonies[f.From].Line != daughter.Line {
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
	if tip == 0 || v.Hearts[tip] == nil || v.Hearts[tip].Home != f.To || !daughter.Established || v.motion.colonies[f.From].Line != daughter.Line {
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
	if cells() <= held || len(v.Colonies()) != 1 {
		t.Fatal("the surviving colony never took over after the front was cleared")
	}
}

// Regression for an old landing left with 57 tiles and one heart. Its
// successor already has a pair, so it must rebuild even without yielding its first heart.
func TestOldColonyRebuildsItsPairAfterTheNextLanding(t *testing.T) {
	v, g := flightFixture(t)
	f := takeOff(t, v)
	for range f.Remaining {
		v.Step(1)
	}
	v.markCore(v.addHeart(f.To+3, 15))
	remaining := v.Hearts[at(9, 0)]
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
		if c == nil || v.motion.colonies[f.To] == nil || c.Line != v.motion.colonies[f.To].Line {
			t.Fatal("lost the original colony or its successor")
		}
		if c.hearts >= 2 && c.size >= broodSize {
			return
		}
	}
	t.Fatalf("the old colony never replaced its second heart: %+v", v.Colonies())
}

func TestMigrationNeedsACompanionInItsOwnColony(t *testing.T) {
	v, _ := flightFixture(t)
	other := at(9, 0)
	v.motion.found(other, other, 0)
	v.Hearts[other].Home = other
	v.Hearts[at(-9, 0)].Home = other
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
	if resumed.motion.colonies[f.From].Line != resumed.motion.colonies[f.To].Line || !resumed.motion.colonies[f.To].Established {
		t.Fatal("forgot the first birth after an immediate loss")
	}
}

func TestNurseryIsAnnouncedBeforeInvestmentAndStaysPut(t *testing.T) {
	v, ground := flightFixture(t)
	parent := v.Hearts[at(0, 0)]
	v.motion.Wait = migrationRest
	parent.Reserve = 100
	v.Step(2)
	id := parent.Nest
	if id == 0 || !v.Tissue(id).Nursery || !v.Tissue(parent.Tile).Budding || v.Tissue(id).Gestation > 0 || !v.sheltered(id, parent.Tile) {
		t.Fatalf("no protected nursery at %d: %+v", id, parent)
	}
	saved := v.Checkpoint()
	replay, err := Restore(ground, 8000, saved)
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []*Invasion{v, replay} {
		h := run.Hearts[parent.Tile]
		// Expanding away from the nursery cannot steal a promised site.
		run.Cells[at(0, 12)] = &Cell{HP: Armor, Source: h.Tile}
		run.Step(2)
		if h.Nest != id || run.Cells[id].Investment != 0 {
			t.Fatal("the site moved or charged early")
		}
		h.Reserve = matureCapacity
		run.Step(2)
		if h.Nest != 0 || run.Tissue(id).Nursery || run.Cells[id].Investment != 1 || run.Tissue(id).Gestation == 0 {
			t.Fatal("a full parent did not pay for the marked site")
		}
		for i := 0; i < 20 && run.Hearts[id] == nil; i++ {
			run.Step(2)
		}
		if child := run.Hearts[id]; child == nil || child.Home != h.Home || child.Reserve != Gestation || child.Mature {
			t.Fatalf("missing paid birth: %+v", child)
		}
	}
	// A cut through even the third ring makes an unfunded site invalid.
	cut, err := Restore(ground, 8000, saved)
	if err != nil {
		t.Fatal(err)
	}
	disk, _ := cut.disk(id)
	cut.release(disk[len(disk)-1])
	cut.Hearts[parent.Tile].Reserve = matureCapacity
	cut.Step(2)
	if cut.Tissue(id).Nursery || cut.Cells[id].Investment != 0 {
		t.Fatal("the colony invested after losing its shelter")
	}
}

func TestLocalBirthRespondsToTheCoreAndTheMarkedSite(t *testing.T) {
	for _, inner := range []bool{false, true} {
		v, _ := flightFixture(t)
		h := v.Hearts[at(0, 0)]
		h.Reserve = 100
		v.motion.Wait = migrationRest
		v.Step(2)
		nest := h.Nest
		if nest == 0 {
			t.Fatal("no site marked")
		}
		// Target the core or the opposite edge far from the chosen nursery.
		disk, _ := v.disk(nest)
		id := at(0, 1)
		if !inner {
			id = 0
			for _, edge := range v.Front() {
				if v.Cells[edge].Source == h.Tile && !slices.Contains(disk[:], edge) {
					id = edge
					break
				}
			}
			if id == 0 {
				t.Fatal("no independent edge")
			}
		}
		for v.Cells[id] != nil {
			if !v.Enclose(id).Hit {
				t.Fatal("could not damage the selected tile")
			}
		}
		h.Reserve = matureCapacity
		v.Step(2)
		if paid := v.Cells[nest].Investment > 0; paid == inner {
			t.Fatalf("core hit=%t, paid=%t, planned=%d, original=%d", inner, paid, h.Nest, nest)
		}
	}
}

// The same heart can reach either side. Each prospective nursery is
// missing exactly one tile from its outer ring.
func forkedColony(t *testing.T) *Invasion {
	t.Helper()
	root := at(0, 0)
	ground := migrationField{hexes()}
	v, err := Start(ground, OutbreakRules(), root)
	if err != nil {
		t.Fatal(err)
	}
	v.Beat = OpeningBeats + CounterBeats + 1
	for _, q := range []int{-4, 0, 4} {
		ring, ok := v.disk(at(q, 0))
		if !ok {
			t.Fatal("incomplete test board")
		}
		for _, id := range ring {
			if id != at(-7, 0) && id != at(7, 0) && v.Cells[id] == nil {
				v.Cells[id] = &Cell{HP: Armor, Source: root}
			}
		}
	}
	h := v.Hearts[root]
	h.Mature, h.Home, h.Reserve, h.Level = true, root, 100, broodLevel
	v.markCore(h)
	v.motion = newMigration(ground)
	v.motion.found(root, root, 0)
	v.event = &event{origin: root, single: true, settings: DefaultSettings()}
	v.event.startCombat(len(v.Cells), 1)
	v.Power = 4
	groups, _ := v.partition()
	v.prepareColonies(groups)
	v.planNurseries(groups)
	if h.Nest != 0 {
		t.Fatalf("premature nursery at %d", h.Nest)
	}
	return v
}

func TestCompletingTheOuterRingSteersTheNextBirth(t *testing.T) {
	for _, side := range []int{-1, 1} {
		v := forkedColony(t)
		h := v.Hearts[at(0, 0)]
		gap, site := at(side*7, 0), at(side*4, 0)
		if v.landSupport(gap) < 2 || v.Cells[gap] != nil {
			t.Fatal("expected a supported gap")
		}
		h.Reserve -= Armor
		if !v.enter(gap, &Cell{HP: Armor, Source: h.Tile, Born: v.Beat}, h) {
			t.Fatal("could not complete the ring")
		}
		v.Step(7)
		if h.Nest != site || !v.Tissue(site).Nursery {
			t.Fatalf("announced %d, want %d", h.Nest, site)
		}
		for range 80 {
			v.Step(7)
			if len(v.Hearts) > 1 {
				break
			}
		}
		if v.Hearts[site] == nil || v.Hearts[h.Tile] != h || v.Hearts[at(-side*4, 0)] != nil {
			t.Fatalf("the choice of side %d was lost", side)
		}
	}
}
