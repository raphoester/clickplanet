package organism

import (
	"reflect"
	"testing"
)

// Six neighbours have boxed in an adult. Its 81 nearest tiles cannot
// unlock bridges, but the outer tissue has safe unoccupied pockets.
func boxedIn(t *testing.T) (*Invasion, migrationField, *Heart) {
	t.Helper()
	v, field := flightFixture(t)
	for _, id := range []uint32{at(-9, 9), at(0, 9), at(9, -9), at(0, -9)} {
		h := v.addHeart(id, 72)
		h.Mature, h.Home, h.Level = true, at(0, 0), broodLevel
		v.markCore(h)
	}
	for id := range field.links {
		if id < nextLand && len(field.links[id]) == 6 && v.Cells[id] == nil {
			v.Cells[id] = &Cell{HP: Armor}
		}
	}
	h := v.Hearts[at(0, 0)]
	h.Level = broodLevel
	h.Experience = 123
	v.Power = 4
	v.event.startCombat(len(v.Cells), len(v.Hearts))
	v.Beat = 120
	return v, field, h
}

func TestBoxedInHeartMovesBeforeLevelling(t *testing.T) {
	v, field, h := boxedIn(t)
	groups, _ := v.partition()
	before := *h
	v.advanceLevels(groups)
	if h.Experience != before.Experience {
		t.Fatal("distant tissue earned XP for a boxed-in heart")
	}
	count := len(v.Cells)
	if !v.roam(groups) {
		t.Fatal("no move despite room on the front")
	}
	dest := h.Tile
	if dest == before.Tile || v.Hearts[dest] != h || v.Hearts[before.Tile] != nil || len(v.Cells) != count || len(v.Hearts) != 7 {
		t.Fatal("a relocation changed the population or land")
	}
	before.Tile, before.Moved, before.From = dest, v.Beat, before.Tile
	if *h != before {
		t.Fatalf("move changed the heart's resources: %+v", h)
	}
	groups, _ = v.partition()
	if !v.fullRing(dest) || v.Cells[dest].HP != 0 || v.Cells[h.From].HP != Armor || v.Cells[h.From].Core != 0 || v.Tissue(dest).MovedFrom != h.From {
		t.Fatal("old or new core is wrong after move")
	}
	var local int
	for id, c := range v.Cells {
		if c.Source == h.From || c.Core == h.From || v.Hearts[c.Source] == nil {
			t.Fatalf("tile %d retained a non-existent heart", id)
		}
		if c.Source == dest {
			local++
		}
	}
	floor, _ := nextLevel(h.Level)
	if local < floor {
		t.Fatalf("moved into %d tiles, needs %d", local, floor)
	}
	v.advanceLevels(groups)
	if h.Experience != before.Experience+floor {
		t.Fatalf("progress and highlighted territory disagree: %+v", h)
	}
	saved := v.Checkpoint()
	resumed, err := Restore(field, 8000, saved)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < moveInterval+1; i++ {
		v.Step(5)
		resumed.Step(5)
		if !reflect.DeepEqual(v.View(), resumed.View()) || v.Tissue(dest).MovedFrom != 0 {
			t.Fatalf("move replayed or diverged at beat %d", v.Beat)
		}
	}
}

func TestMovementRespectsThreatsRestAndExistingPlans(t *testing.T) {
	for name, setup := range map[string]func(*Invasion, *Heart){
		"wounded":       func(v *Invasion, h *Heart) { h.Wounded = v.Beat - 1 },
		"charging":      func(v *Invasion, h *Heart) { v.motion.Charge = h.Tile },
		"nursery":       func(_ *Invasion, h *Heart) { h.Nest = at(2, 0) },
		"just moved":    func(v *Invasion, h *Heart) { h.Moved = v.Beat - moveInterval },
		"no power":      func(v *Invasion, _ *Heart) { v.Power = 0 },
		"held":          func(v *Invasion, _ *Heart) { v.event.settings.Contain = true },
		"still growing": func(_ *Invasion, h *Heart) { h.Level = firstLevel },
		"no room": func(v *Invasion, h *Heart) {
			for id, other := range v.Hearts {
				if id != h.Tile {
					other.Wounded = v.Beat
				}
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			v, _, h := boxedIn(t)
			setup(v, h)
			groups, _ := v.partition()
			if v.roam(groups) {
				t.Fatalf("unexpected relocation: %+v", h)
			}
		})
	}
}

func TestOldSponsorshipRestoresOnlyTheLocalTerritory(t *testing.T) {
	v, field, h := boxedIn(t)
	v.partition()
	id := at(-12, 0)
	supplier := v.Cells[id].Source
	if supplier == h.Tile || supplier == 0 {
		t.Fatal("not a distant tile")
	}
	v.Cells[id].Sponsor = h.Tile
	resumed, err := Restore(field, 8000, v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Tissue(id).Source != supplier || resumed.Cells[id].Sponsor != 0 {
		t.Fatal("restored a distant credit")
	}
}

func TestRetractionSurvivesRestartAndNeverScoresASecondKill(t *testing.T) {
	v, ground := flightFixture(t)
	v.partition()
	centre, right := at(0, 0), at(9, 0)
	left := at(-9, 0)
	for _, id := range []uint32{centre, right} {
		v.Hearts[id].Reserve = 1
		if !v.Enclose(id).Killed {
			t.Fatalf("missing lethal impact at %d", id)
		}
	}
	if len(v.fallen) != 2 || v.Cells[at(2, 0)] == nil {
		t.Fatal("neighbouring tiles must remain available until the journal has been replayed")
	}
	v.event.settings.Paused = true
	v.Step(7)
	s := v.Checkpoint()
	resumed, err := Restore(ground, 8000, s)
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []*Invasion{v, resumed} {
		if len(run.fallen) != 2 {
			t.Fatal("lost the pending collapse during a pause")
		}
		// Freeze expansion to isolate the retraction from new purchases.
		run.event.settings.Paused = false
		run.event.settings.Contain = true
		run.Step(0)
		if len(run.fallen) != 0 || run.Cells[at(3, 0)] != nil || run.Cells[at(6, 0)] != nil ||
			run.Cells[at(4, 0)] == nil || run.Hearts[left] == nil || len(run.Hearts) != 1 {
			t.Fatal("incorrect radius or a neighbouring heart lost its life")
		}
		if run.Cells[at(1, 0)] != nil || run.Freed[at(1, 0)] != run.Beat {
			t.Fatal("missing retraction at the former lobe")
		}
	}
	if !reflect.DeepEqual(v.View(), resumed.View()) {
		t.Fatal("retraction diverged after restart")
	}
	s.Fallen[0] = 9000
	if _, err := Restore(ground, 8000, s); err == nil {
		t.Fatal("accepted a collapse outside the board")
	}
}

func TestRetractionSpareCoresAndBudsAndNeverJumpWater(t *testing.T) {
	v, _ := flightFixture(t)
	centre, other, embryo := at(0, 0), at(4, 0), at(-3, 0)
	h := v.addHeart(other, 25)
	v.markCore(h)
	v.Cells[embryo].Investment = 5
	across := centre + nextLand
	v.Cells[across] = &Cell{HP: Armor}
	v.release(centre)
	v.retract()
	if v.Cells[at(3, 0)] == nil || v.Cells[at(3, 0)].Core != other ||
		v.Cells[embryo] == nil || v.Cells[across] == nil || v.Cells[at(0, 3)] != nil {
		t.Fatal("collapse escaped the local body or erased a protected organ")
	}
	v.Cells[at(0, 3)] = &Cell{HP: Armor}
	v.retract()
	if v.Cells[at(0, 3)] == nil {
		t.Fatal("replayed the retraction on new tissue")
	}
}

func TestOrdinaryGrowthWaitsAfterALiberation(t *testing.T) {
	v, _ := flightFixture(t)
	skin := at(6, 2)
	v.release(skin)
	v.event.settings.Contain = true
	for range WindowBeats {
		v.Step(0)
		if _, ok := v.Freed[skin]; !ok {
			t.Fatal("ordinary growth forgot a recent liberation")
		}
	}
	v.Step(0)
	if _, ok := v.Freed[skin]; ok {
		t.Fatal("recovery outlasted the window")
	}
}
