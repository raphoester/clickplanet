package organism

import (
	"errors"
	"reflect"
	"testing"
)

// Send a real convoy, then hit an outlying chamber. This also exercises
// the settlement delay and the remaining division cooldown.
func convoyAtRisk(t *testing.T) (*Invasion, migrationField, uint32) {
	t.Helper()
	v, ground := divisionFixture(t)
	f := launchDivision(t, v)
	for range f.Remaining {
		v.Step(2)
	}
	groups, _ := v.partition()
	v.prepareColonies(groups)
	for _, g := range groups {
		if g.heart.Home == f.To && len(g.edge) > 0 {
			return v, ground, g.heart.Tile
		}
	}
	t.Fatal("no exposed outpost")
	return nil, ground, 0
}

func loseChamber(t *testing.T, v *Invasion, tile uint32) {
	t.Helper()
	v.Hearts[tile].Reserve = 1
	if !v.Enclose(tile).Killed {
		t.Fatal("failed to take a heart")
	}
}

func TestOutpostReceivesAPaidCoreWithoutUndoingTheKill(t *testing.T) {
	v, ground, loss := convoyAtRisk(t)
	home := v.Hearts[loss].Home
	loseChamber(t, v, loss)
	// The usual save can be taken between the fatal hit and the next pulse.
	restored, err := Restore(ground, 8000, v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []*Invasion{v, restored} {
		run.Beat++
		run.retract()
		run.advanceMigration()
		groups, _ := run.partition()
		run.prepareColonies(groups)
		before := make(map[uint32]Heart)
		for id, h := range run.Hearts {
			before[id] = *h
		}
		area, rest := len(run.Cells), run.GroupRest()
		if !run.reinforce(groups) {
			t.Fatalf("no response to %d: %+v", loss, run.motion.dispersal)
		}
		moved := 0
		for id, h := range run.Hearts {
			if h.Moved != run.Beat {
				continue
			}
			moved++
			old := before[h.From]
			if h.Home != home || old.Home == home || h.From >= nextLand || h.Tile < nextLand || old.Reserve != h.Reserve ||
				old.Level != h.Level || old.Experience != h.Experience || h.Credit != old.Credit || !run.inTransit(h) ||
				run.Tissue(id).MovedFrom != h.From || run.Hearts[h.From] != nil || run.motion.division.Vacated[h.From] <= run.Beat {
				t.Fatalf("wrong replacement: %+v -> %+v", old, h)
			}
		}
		groups, fragments := run.partition()
		run.prepareColonies(groups)
		if moved != 1 || len(run.fallen) != 0 || len(run.Hearts) != len(before) || len(run.Cells) != area || len(fragments) != 0 ||
			run.Cells[loss] != nil || run.GroupRest() != rest || run.motion.colonies[home].hearts != divisionHearts {
			t.Fatalf("wrong balance after reinforcement: moved=%d hearts=%d cells=%d fragments=%d", moved, len(run.Hearts), len(run.Cells), len(fragments))
		}
		if run.reinforce(groups) {
			t.Fatal("spent the same order twice")
		}
	}
	if !reflect.DeepEqual(v.View(), restored.View()) {
		t.Fatal("different transfer after restart")
	}
	again, err := Restore(ground, 8000, restored.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	next := again.motion.dispersal.ReliefAt
	if next != again.Beat+reliefRest {
		t.Fatal("restarting lost the shared relief clock")
	}
	for _, id := range again.Centres() {
		if id >= nextLand {
			loseChamber(t, again, id)
			break
		}
	}
	again.Step(3)
	for _, h := range again.Hearts {
		if h.Moved == again.Beat {
			t.Fatal("a second raid reset the shared clock")
		}
	}
}

func TestReinforcementNeedsSurvivorsRoomAndASafeDonor(t *testing.T) {
	for _, tc := range []string{"shielded", "alone", "established", "wounded", "poor", "small", "contained", "paused", "idle", "braking", "flight", "no raid"} {
		t.Run(tc, func(t *testing.T) {
			v, ground, loss := convoyAtRisk(t)
			if tc == "no raid" {
				v.drain(v.Hearts[loss], matureCapacity)
			} else {
				loseChamber(t, v, loss)
			}
			v.Beat++
			v.retract()
			v.advanceMigration()
			groups, _ := v.partition()
			v.prepareColonies(groups)
			switch tc {
			case "contained":
				v.event.settings.Contain = true
			case "paused":
				v.event.settings.Paused = true
			case "idle":
				v.Power = 0
			case "braking":
				v.event.response = Braking
			case "flight":
				v.motion.Flight = Flight{From: v.event.origin, To: loss, Remaining: FlightBeats}
			case "shielded":
				for id := range ground.links {
					if id >= nextLand && v.Cells[id] == nil {
						ground.blocked.Add(id)
					}
				}
			case "alone":
				for _, g := range groups {
					if g.heart.Tile >= nextLand {
						g.root().land.hearts = 1
					}
				}
			case "established":
				v.motion.colonies[v.motion.dispersal.Outpost].size = divisionHearts * broodSize
			case "wounded":
				for _, g := range groups {
					if g.heart.Tile < nextLand {
						g.heart.Wounded = v.Beat
					}
				}
			case "poor":
				for _, g := range groups {
					if g.heart.Tile < nextLand {
						g.heart.Reserve = matureReserve
					}
				}
			case "small":
				for _, g := range groups {
					if g.heart.Tile < nextLand {
						g.root().land.hearts = divisionHearts
					}
				}
			}
			before := v.View()
			if v.reinforce(groups) || !reflect.DeepEqual(before, v.View()) || v.motion.dispersal.ReliefAt != 0 {
				t.Fatal("failed order changed the world")
			}
		})
	}
}

func TestOutpostLossFundsABirthEvenDuringSettlement(t *testing.T) {
	v, _, loss := convoyAtRisk(t)
	// Strip every lobe so there is no tissue left to salvage.
	for id, c := range v.Cells {
		if id != loss && c.Core == loss {
			v.release(id)
		}
	}
	loseChamber(t, v, loss)
	v.Beat++
	v.retract()
	v.advanceMigration()
	groups, _ := v.partition()
	v.prepareColonies(groups)
	if v.motion.dispersal.Pending || !v.settling() {
		t.Fatal("need an unfunded loss during settlement")
	}
	// With 15 adults on 1,179 tiles there is no space for a sixteenth.
	// Sending one overseas frees room at home to raise its replacement.
	if v.disperse(groups) != nil || !v.reinforce(groups) {
		t.Fatal("a crowded mainland must send an adult before it can breed")
	}
	groups, _ = v.partition()
	v.prepareColonies(groups)
	for _, g := range groups {
		if g.heart.Tile < nextLand {
			g.heart.Reserve = matureReserve + reclaimed - 1
		}
	}
	if v.disperse(groups) != nil {
		t.Fatal("paid from the emergency reserve")
	}
	for _, g := range groups {
		if g.heart.Tile < nextLand {
			g.heart.Reserve++
		}
	}
	outpost := v.motion.colonies[v.motion.dispersal.Outpost]
	size := outpost.size
	outpost.size = outpost.hearts * broodSize
	if v.disperse(groups) != nil {
		t.Fatal("a self-sufficient outpost bypassed the settlement delay")
	}
	outpost.size = size
	parent := v.disperse(groups)
	if parent == nil || parent.heart.Tile >= nextLand || parent.heart.Reserve != matureReserve {
		t.Fatal("no remote parent paid for the bud")
	}
	var bud uint32
	for id, c := range v.Cells {
		if c.Investment > 0 {
			if bud != 0 || c.Source != parent.heart.Tile || c.Investment != reclaimed {
				t.Fatal("invalid bud or duplicate")
			}
			bud = id
		}
	}
	if bud == 0 {
		t.Fatal("no bud")
	}
	v.Beat++
	groups, _ = v.partition()
	v.prepareColonies(groups)
	for _, g := range groups {
		if g.heart == parent.heart {
			v.tend(g)
		}
	}
	if v.Hearts[bud] == nil || v.Hearts[bud].Reserve != Gestation || parent.heart.Reserve != matureReserve-broodPayment {
		t.Fatal("missing child or incorrect debit")
	}
	v.Beat = v.motion.dispersal.Next
	if v.disperse(groups) != nil {
		t.Fatal("reused a paid loss")
	}
}

func TestReliefCheckpointValidation(t *testing.T) {
	v, ground, loss := convoyAtRisk(t)
	s := v.Checkpoint()
	s.Motion.Colonies[0].Fallen = loss
	if _, err := Restore(ground, 8000, s); !errors.Is(err, ErrCheckpoint) {
		t.Fatal("accepted a fictitious loss")
	}
	loseChamber(t, v, loss)
	v.Step(3)
	s = v.Checkpoint()
	s.Motion.Dispersal.ReliefAt = v.Beat + reliefRest + 1
	if _, err := Restore(ground, 8000, s); !errors.Is(err, ErrCheckpoint) {
		t.Fatal("accepted an unbounded relief cooldown")
	}
}

// A sibling can afford to open its first collecting tile at 39 energy,
// even though ordinary growth waits for the landing's 72-unit buffer.
func TestRaidFundsAnIntactFlankBeforeTheFirstDeath(t *testing.T) {
	v, _, target := convoyAtRisk(t)
	home := v.Hearts[target].Home
	for _, h := range v.Hearts {
		if h.Home == home {
			h.Reserve = matureReserve + Armor - 1
		}
	}
	if !v.Enclose(target).Hit {
		t.Fatal("missed the heart")
	}
	v.Beat++
	v.advanceMigration()
	groups, _ := v.partition()
	v.prepareColonies(groups)
	v.feed(groups)
	v.cuts(v.survey(groups))
	var donor, receiver, attacked *basin
	for _, g := range groups {
		switch {
		case g.heart.Tile == target:
			attacked = g
		case g.heart.Home == home && v.reliefFlank(g) && v.growthSite(g) != 0:
			receiver = g
		case g.heart.Home != home && g.links == 6 && g.body > 0 && g.heart.Reserve > matureReserve+frontierBudget:
			donor = g
		}
	}
	if donor == nil || receiver == nil || attacked == nil {
		t.Fatal("missing donor, flank or target")
	}
	// One point of shared supply, contested by a lone founder.
	other := aidLine(v, matureReserve+10, matureReserve)[1]
	before := donor.heart.Reserve
	v.circulate([]*basin{donor, attacked, other, receiver}, 1)
	h := receiver.heart
	if h.AidFrom != donor.heart.Tile || h.Aid != 1 || !h.RemoteAid || donor.heart.Reserve != before-1 ||
		attacked.heart.Aid != 0 || other.heart.Aid != 0 || v.growthReserve(h) != 2*matureReserve {
		t.Fatal("wrong transfer priority, price or target")
	}
	area := len(v.Cells)
	v.tend(receiver)
	if len(v.Cells) != area+1 || h.Reserve != matureReserve {
		t.Fatal("did not buy exactly one ordinary tile")
	}
}

func TestOutpostCanFallDespiteRelief(t *testing.T) {
	v, _, loss := convoyAtRisk(t)
	home := v.Hearts[loss].Home
	// Leave room for a birth on the mainland. Its lower-numbered
	// casualties must not hide a simultaneous wipeout overseas.
	v.event.settings.Automatic = false
	loseChamber(t, v, at(-14, -14))
	loseChamber(t, v, at(-14, 0))
	loseChamber(t, v, at(-14, 14))
	for _, id := range v.Centres() {
		if v.Hearts[id].Home == home {
			loseChamber(t, v, id)
		}
	}
	v.Step(5)
	if v.motion.colonies[home] != nil || v.motion.dispersal.ReliefAt != 0 {
		t.Fatal("reoccupied a defeated site")
	}
	if v.motion.dispersal.Loss < nextLand || v.motion.dispersal.Next <= v.Beat {
		t.Fatal("the wiped-out group lost its chance to reproduce elsewhere")
	}
	before := len(v.Hearts)
	v.Step(5)
	if len(v.Hearts) != before+1 {
		t.Fatal("the surviving colony did not finish one replacement")
	}
	for _, h := range v.Hearts {
		if h.Home == home || h.Tile >= nextLand {
			t.Fatal("revived a lost group")
		}
	}
}
