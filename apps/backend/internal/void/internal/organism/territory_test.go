package organism

import (
	"reflect"
	"testing"
)

func TestTerritoryFollowsPhysicalFootprint(t *testing.T) {
	v := &Invasion{motion: &migration{}}
	a, b := &basin{}, &basin{}
	groups := []*basin{a, b}
	for _, step := range []struct {
		size int
		want *basin
	}{{70, nil}, {71, a}, {65, a}, {60, nil}, {62, nil}, {26, b}, {40, nil}} {
		a.land.tiles, b.land.tiles = step.size, 100-step.size
		if got := v.excessBody(groups); got != step.want {
			t.Fatalf("wrong source at %d%%", step.size)
		}
	}
}

func TestTerritoryTargetFollowsEstablishedFronts(t *testing.T) {
	v := &Invasion{motion: &migration{}}
	large := &basin{land: territory{hearts: 45, tiles: 4500}}
	groups := make([]*basin, 1, 5)
	groups[0] = large
	for range 3 {
		groups = append(groups, &basin{land: territory{hearts: 12, tiles: 1500}})
	}
	landing := &basin{land: territory{hearts: divisionHearts, tiles: divisionArea}}
	groups = append(groups, landing)
	if v.excessBody(groups) != nil {
		t.Fatal("the landing alone should not increase pressure on the source")
	}
	// Five viable bodies, one has more than twice the average share.
	landing.land.tiles = 1000
	if v.excessBody(groups) != large {
		t.Fatal("missed a dominant body hidden by worldwide growth")
	}
	large.land.tiles, landing.land.tiles = 3500, 2000
	if v.excessBody(groups) != large {
		t.Fatal("stopped before the largest share fell to 30%")
	}
	// The same physical footprint becomes acceptable if one front falls.
	landing.land.hearts--
	if v.excessBody(groups) != nil {
		t.Fatal("kept the old target after the fifth body lost a heart")
	}
	landing.land.hearts++
	if v.excessBody(groups) != nil {
		t.Fatal("restarted inside the 30–40% band")
	}
}

func TestTerritoryAgeIsLocalToEachBody(t *testing.T) {
	v := &Invasion{motion: &migration{}}
	a := &basin{land: territory{hearts: 25, tiles: 4000, old: 801}}
	b := &basin{land: territory{hearts: 40, tiles: 6000, old: 200}}
	groups := []*basin{a, b}
	if v.excessBody(groups) != a {
		t.Fatal("growth overseas hid an old occupation in the smaller body")
	}
	a.land.old, b.land.old = 400, 600
	if v.excessBody(groups) != nil {
		t.Fatal("failed to stop once the old share fell back to the target")
	}
	a.land.old, a.land.hearts = 3000, 10
	if v.excessBody(groups) != a {
		t.Fatal("ten hearts can send a smaller group off old terrain")
	}
	a.land.hearts--
	if v.excessBody(groups) != nil {
		t.Fatal("an old group cannot send more than half its hearts away")
	}
}

// Two disjoint, growing bodies of the same family. Only the smaller body
// has spare energy. The transfer clock is closed throughout the test.
func territoryFixture(t *testing.T) (*Invasion, migrationField) {
	t.Helper()
	v, ground := divisionFixture(t)
	for _, r := range []int{-7, 0, 7} {
		delete(v.Hearts, at(14, r))
	}
	for _, h := range v.Hearts {
		h.Reserve = matureReserve
	}
	for r := -18; r <= 18; r++ {
		delete(v.Cells, at(18, r))
	}
	for _, q := range []int{-3, 3} {
		centre := at(q, 0) + nextLand
		ring, _ := routes(ground, []uint32{centre}, 4)
		for _, id := range ring {
			if v.Cells[id] == nil {
				v.Cells[id] = &Cell{HP: Armor, Hit: -2}
			}
		}
		h := v.addHeart(centre, 100)
		h.Home, h.Mature = v.event.origin, true
		v.markCore(h)
	}
	v.event.startCombat(len(v.Cells), len(v.Hearts))
	v.motion.Wait, v.Power = migrationRest, 4
	return v, ground
}

func TestTerritoryShiftsOnlyAgainstPaidGrowth(t *testing.T) {
	v, ground := territoryFixture(t)
	area := len(v.Cells)
	for id := range ground.links {
		if id >= nextLand || v.Cells[id] == nil {
			ground.blocked.Add(id)
		}
	}
	v.Step(4)
	if len(v.Cells) != area || len(v.Freed) != 0 {
		t.Fatal("blocked destination cost territory")
	}
	for id := range ground.links {
		if id >= nextLand {
			ground.blocked.Delete(id)
		}
	}
	v.Step(4)
	if len(v.Cells) < area || len(v.Freed) != 1 || v.Migration() != (Flight{}) {
		t.Fatalf("expected one paid shift between flights, area %d → %d, released %d", area, len(v.Cells), len(v.Freed))
	}
	for id := range v.Freed {
		if id >= nextLand || v.motion.division.Vacated[id] != v.Beat+vacancyBeats {
			t.Fatal("wrong departure site or regrowth time")
		}
	}
	if _, fragments := v.partition(); len(fragments) != 0 {
		t.Fatal("a strategic withdrawal orphaned live tissue")
	}
	saved := v.Checkpoint()
	if len(saved.Motion.Division.Vacated) != 0 || len(saved.Motion.EarlyVacancies) != 1 {
		t.Fatal("an older reader would reject withdrawals before the first convoy")
	}
	restart, err := Restore(ground, 8000, saved)
	if err != nil {
		t.Fatal(err)
	}
	for range 10 {
		v.Step(4)
		restart.Step(4)
	}
	if !reflect.DeepEqual(restart.Cells, v.Cells) || !reflect.DeepEqual(restart.motion.division, v.motion.division) {
		t.Fatal("restart changed the decisions")
	}
}

type defendedFront struct {
	migrationField
	contacts int
}

func (g *defendedFront) CombatSite(id uint32) Site { return g.Site(id) }

func (g *defendedFront) Intercept(id uint32, _ int) (bool, int) {
	if id >= nextLand {
		g.contacts++
	}
	return true, 0
}

func TestTerritoryDoesNotWithdrawForAConsumedShield(t *testing.T) {
	v, ground := territoryFixture(t)
	shields := &defendedFront{migrationField: ground}
	v.ground = shields
	before := len(v.Cells)
	// Historical growth leaves room to withdraw. The fresh contact
	// still has to result in new territory on this particular beat.
	v.event.history[v.event.cursor] = before - 1
	v.Step(4)
	if shields.contacts == 0 || len(v.Cells) != before || len(v.Freed) != 0 {
		t.Fatalf("contacts %d, area %d → %d, released %d", shields.contacts, before, len(v.Cells), len(v.Freed))
	}
}

func TestTerritoryWaitsForANewSurveyAfterLosingAHeart(t *testing.T) {
	v, _ := territoryFixture(t)
	groups, _ := v.partition()
	source := v.balanceTerritory(groups)
	v.cuts(v.survey(groups))
	if source == nil || v.oldRim(groups, source) == 0 {
		t.Fatal("expected a safe edge before losing the heart")
	}
	groups[len(groups)-1].root().land.grew = true
	v.event.history[v.event.cursor] -= 2
	h := v.Hearts[at(-3, 0)+nextLand]
	v.drain(h, h.Reserve)
	v.addHeart(at(-4, 0)+nextLand, Gestation)
	v.withdraw(groups, source)
	if len(v.Hearts) != len(groups) || len(v.Freed) != 1 || len(v.motion.division.Vacated) != 0 {
		t.Fatal("a replacement birth allowed withdrawal on an obsolete survey")
	}
}

func TestOldGroundCannotBeReplacedByGivingUpFreshLand(t *testing.T) {
	v, _ := territoryFixture(t)
	v.Beat = oldGround
	for _, c := range v.Cells {
		c.Born = 1
	}
	groups, _ := v.partition()
	v.cuts(v.survey(groups))
	source := v.balanceTerritory(groups)
	id := v.oldRim(groups, source)
	if id == 0 {
		t.Fatal("expected a safe edge to test")
	}
	v.motion.division.Dominant = false
	v.motion.division.Stale = true
	if v.oldRim(groups, source) != 0 {
		t.Fatal("would trade away a young edge while only the interior is too old")
	}
	v.Cells[id].Born = 0
	if v.oldRim(groups, source) != id {
		t.Fatal("did not release the eligible edge when it reached a day")
	}
}

func TestTerritoryRequiresAnEstablishedAlternative(t *testing.T) {
	v, _ := territoryFixture(t)
	groups, _ := v.partition()
	v.motion.division.Rest = divisionRest
	if v.balanceTerritory(groups) == nil {
		t.Fatal("a flight cooldown disabled territorial decisions")
	}
	// A cut can leave two individual hearts with the same home but no
	// longer enough connected tissue for a joint settlement.
	for r := -18; r <= 18; r++ {
		delete(v.Cells, at(0, r)+nextLand)
	}
	v.event.startCombat(len(v.Cells), len(v.Hearts))
	groups, _ = v.partition()
	if v.balanceTerritory(groups) != nil {
		t.Fatal("the old body kept giving ground after the second one split")
	}
}

func TestTerritoryRespectsLossAndControls(t *testing.T) {
	for _, step := range []struct {
		name string
		set  func(*Invasion)
	}{
		{"loss", func(v *Invasion) { v.event.history[v.event.cursor]++ }},
		{"pause", func(v *Invasion) { v.event.settings.Paused = true }},
		{"contain", func(v *Invasion) { v.event.settings.Contain = true }},
		{"defend", func(v *Invasion) { v.event.response = Defending }},
		{"brake", func(v *Invasion) { v.event.response = Braking }},
		{"idle", func(v *Invasion) { v.Power = 0 }},
	} {
		t.Run(step.name, func(t *testing.T) {
			v, _ := territoryFixture(t)
			groups, _ := v.partition()
			step.set(v)
			if v.balanceTerritory(groups) != nil {
				t.Fatal("a withdrawal was authorized")
			}
		})
	}
}

func TestTerritoryProtectsTheSupplyNetwork(t *testing.T) {
	v := launch(t, at(-5, 0), at(5, 0))
	for q := -3; q <= 3; q++ {
		v.Cells[at(q, 0)] = &Cell{HP: Armor}
	}
	survey := func() {
		groups, _ := v.partition()
		v.cuts(v.survey(groups))
	}
	id := at(0, 0)
	survey()
	if v.safeRim(id) {
		t.Fatal("the only link between hearts can be withdrawn")
	}
	for q := -2; q <= 1; q++ {
		v.Cells[at(q, 1)] = &Cell{HP: Armor}
	}
	if v.safeRim(id) {
		t.Fatal("growth after the survey was counted as a safe alternative")
	}
	survey()
	if !v.safeRim(id) {
		t.Fatal("the new route should allow a withdrawal")
	}
	c := v.Cells[id]
	c.Thin = true
	if v.safeRim(id) {
		t.Fatal("player tissue was eligible for withdrawal")
	}
	c.Thin = false
	v.Cells[id+1].Investment = 1
	if v.safeRim(id) {
		t.Fatal("exposed an embryo")
	}
	v.Cells[id+1].Investment = 0
	v.sea.anchors = map[uint32][]*lane{id: {{}}}
	if v.safeRim(id) {
		t.Fatal("sacrificed a sea anchor")
	}
}
