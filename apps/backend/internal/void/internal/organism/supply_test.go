package organism

import (
	"reflect"
	"testing"
)

func TestNurseryPrefersThreeCompleteLayers(t *testing.T) {
	root := at(0, 0)
	v, err := StartMature(hexes(), DefaultRules(), root)
	if err != nil {
		t.Fatal(err)
	}
	groups, _ := v.partition()
	g := groups[0]
	// On the radius-seven opening, the farthest eligible site with
	// three intact layers lies four steps from the parent.
	if id := v.nursery(g); id == 0 || v.nurseryCover(id) != 3 {
		t.Fatal("selected a rim site despite a sheltered interior", id)
	}
	// A narrow colony must still be able to reproduce. Keep the most
	// protected available site, then use distance as the tie-break.
	sites := []uint32{at(4, 0), at(5, 0), at(6, 0)}
	for q := 4; q <= 6; q++ {
		g.cells = sites[q-4:]
		if got := v.nursery(g); got != at(q, 0) {
			t.Fatalf("wanted shelter at %d, got %d", q, got)
		}
	}
}

func TestGrowthWaitsForASecondAttachment(t *testing.T) {
	root, first, next, side := at(0, 0), at(2, 0), at(3, 0), at(1, 1)
	v := launch(t, root)
	initial := v.Hearts[root].Reserve
	f := v.ground.(*field)
	for id := range f.links {
		if v.Cells[id] == nil && id != first && id != next {
			f.blocked.Add(id)
		}
	}
	for range 10 {
		v.Step(10)
	}
	if len(v.Cells) != 7 || v.Hearts[root].Reserve != initial {
		t.Fatal("spent energy on a single-file advance")
	}
	f.blocked.Delete(side)
	for range 3 {
		v.Step(4)
	}
	if v.Cells[side] == nil || v.Cells[first] == nil || v.Cells[next] != nil {
		t.Fatal("did not widen the base before advancing", v.Tiles())
	}
}

func TestDenseBranchNeedsIndependentSupply(t *testing.T) {
	// The far patch has many local neighbours but only a single-file
	// road to the left heart. Growth must wait for independent supply.
	left, right, beyond := at(0, 0), at(6, 0), at(7, 1)
	for _, local := range []bool{false, true} {
		v := launch(t, left, right)
		f := v.ground.(*field)
		if !local {
			delete(v.Hearts, right)
			v.Cells[right] = &Cell{HP: Armor}
		}
		for q := 2; q <= 4; q++ {
			v.Cells[at(q, 0)] = &Cell{HP: Armor}
		}
		for id := range f.links {
			if v.Cells[id] == nil && id != beyond {
				f.blocked.Add(id)
			}
		}
		v.Step(1)
		if (v.Cells[beyond] != nil) != local {
			t.Fatalf("growth beyond the bottleneck, local heart %t", local)
		}
	}
}

func TestReinforceBeforeACutAndOnReconnection(t *testing.T) {
	left, right, gate := at(-2, 0), at(2, 0), at(0, 0)
	for _, joined := range []bool{true, false} {
		v := launch(t, left, right)
		if joined {
			v.Cells[gate] = &Cell{HP: Armor}
		}
		start := len(v.Cells)
		v.Step(1)
		if v.Cells[gate] == nil {
			t.Fatal("lost the direct route")
		}
		spent := 36 - v.Hearts[left].Reserve - v.Hearts[right].Reserve
		if gained := len(v.Cells) - start; gained > 3 || spent != Armor*gained {
			t.Fatal("unfunded or excessive reinforcement", gained, spent)
		}
		for _, c := range v.Cells {
			if c.Born == v.Beat && c.HP != Armor {
				t.Fatal("unarmoured reinforcement")
			}
		}
		v.release(gate)
		v.Hearts[left].Reserve, v.Hearts[left].Wounded = 1, v.Beat
		v.Hearts[right].Reserve = 25
		v.Step(0)
		if len(v.Transfers) == 0 {
			t.Fatalf("removing one tile still severed supply, already joined %t", joined)
		}
	}
}

func TestLivingEndsMeetAcrossTwoMissingTiles(t *testing.T) {
	left, right := at(-2, 0), at(3, 0)
	v := launch(t, left, right)
	v.Step(1)
	for q, want := range []uint32{left, right} {
		c := v.Cells[at(q, 0)]
		if c == nil || c.HP != Armor || c.Source != want || v.Hearts[want].Reserve != 18-Armor {
			t.Fatal("one of the living ends did not pay for its half of the join", q, c)
		}
	}
	if len(v.Cells) != 16 || len(v.Transfers) != 0 {
		t.Fatal("unrelated growth or energy teleported across a cut")
	}
}

func TestHealthyHeartPaysForRescueWithoutDrainingTheVictim(t *testing.T) {
	left, right := at(-2, 0), at(3, 0)
	v := launch(t, left, right)
	v.Hearts[left].Reserve, v.Hearts[left].Wounded = 1, 0
	v.Hearts[right].Reserve = 24
	v.Step(1)
	if len(v.Cells) != 16 || v.Hearts[left].Reserve != 1 || v.Hearts[right].Reserve != 24-2*Armor {
		t.Fatal("support crossed a gap or came out of the victim's life")
	}
	v.Step(0)
	if len(v.Transfers) == 0 {
		t.Fatal("no supply returned over the paid route")
	}
}

func TestLivingRescueHonoursGraceAndControls(t *testing.T) {
	left, right, gate := at(-2, 0), at(2, 0), at(0, 0)
	v := launch(t, left, right)
	v.Cells[gate] = &Cell{HP: Armor}
	cut(t, v, gate)
	v.Step(1)
	if v.Cells[gate] != nil || len(v.Cells) != 14 {
		t.Fatal("the cut was bypassed during the players' grace beat")
	}
	v.event = &event{origin: left, settings: Settings{Strength: 100, Contain: true}}
	v.event.startCombat(14, 2)
	v.Step(1)
	if len(v.Cells) != 14 {
		t.Fatal("reconnection ignored containment")
	}
	if err := v.Tune(Settings{Strength: 100}); err != nil {
		t.Fatal(err)
	}
	v.Step(1)
	if v.Cells[gate] == nil || len(v.Cells) != 15 {
		t.Fatal("the single available slot was not used for direct contact", v.Tiles())
	}
}

type guardedGap struct {
	*field
	gate uint32
	hits int
}

func (g *guardedGap) CombatSite(id uint32) Site { return g.Site(id) }

func (g *guardedGap) Intercept(id uint32, _ int) (bool, int) {
	if id != g.gate {
		return false, 0
	}
	g.hits++
	return g.hits == 1, 0
}

func TestBlockedRescuePaysOnceThenRetriesTheSameRoute(t *testing.T) {
	left, right, gate := at(-2, 0), at(2, 0), at(0, 0)
	v := launch(t, left, right)
	f := &guardedGap{field: v.ground.(*field), gate: gate}
	v.ground = f
	v.Step(1)
	if f.hits != 1 || len(v.Cells) != 14 || v.Hearts[left].Reserve+v.Hearts[right].Reserve != 36-Armor {
		t.Fatal("shield was bypassed, free, or hit from both sides in one beat")
	}
	v.Step(1)
	if f.hits != 2 || v.Cells[gate] == nil || v.Cells[gate].HP != Armor {
		t.Fatal("never retried the armoured direct route")
	}
}

func TestRescueCannotReviveAHeartKilledByInterception(t *testing.T) {
	v := launch(t, at(-2, 0), at(2, 0))
	v.ground = drainingGround{v.ground.(*field)}
	v.Step(1)
	if len(v.Hearts) != 1 || len(v.Cells) != 13 || len(v.Transfers) != 0 {
		t.Fatal("continued the join after a lethal interception")
	}
}

func TestUnsupportedShoreDoesNotHoldTheVolley(t *testing.T) {
	// One anchor on safe land and another beyond a single neck. An
	// unlaunchable second lane must not keep the paid one in Budding.
	root, safe, neck, tip := at(0, 0), at(0, -1), at(1, 0), at(2, 0)
	f := hexes()
	f.passages = []Passage{{{safe, at(10, 0)}, {tip, at(11, 0)}}}
	v, err := Start(f, DefaultRules(), root)
	if err != nil {
		t.Fatal(err)
	}
	v.Cells[tip] = &Cell{HP: Armor, Source: root}
	for _, near := range f.Neighbours(neck) {
		if v.Cells[near] == nil {
			f.blocked.Add(near)
		}
	}
	v.Step(1)
	lanes := v.Filaments()
	if len(lanes) != 1 || lanes[0].From != safe || lanes[0].Remaining != ChargeBeats+TravelBeats {
		t.Fatal("unsupported shore consumed energy or held up the crossing", lanes)
	}
}

func TestSimultaneousRescuesSurviveCheckpoint(t *testing.T) {
	left, centre, right := at(-5, 0), at(0, 0), at(5, 0)
	v := launch(t, right, centre, left)
	v.event = &event{origin: centre, settings: Settings{Strength: 100}}
	v.event.startCombat(100, 3)
	v.Beat = 100
	v.Step(1)
	if v.Hearts[centre].Reserve != 18-Armor || (v.Cells[at(-2, 0)] == nil) == (v.Cells[at(2, 0)] == nil) {
		t.Fatal("one centre funded two competing joins", v.Tiles())
	}
	restored, err := Restore(v.ground, at(18, 18), v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	for range 20 {
		v.Step(8)
		restored.Step(8)
		if !reflect.DeepEqual(v.View(), restored.View()) {
			t.Fatal("reconstructed supply paths diverged", v.Beat)
		}
	}
	groups, _ := v.partition()
	if len(v.survey(groups).components) != 1 {
		t.Fatal("an isolated heart never received a second chance")
	}
}
