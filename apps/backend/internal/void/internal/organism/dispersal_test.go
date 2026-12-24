package organism

import (
	"errors"
	"testing"
)

// Kill a separate colony before the next partition. The mainland
// remains alive and has room, with no need for a flight.
func fallenColony(t *testing.T) (*Invasion, migrationField, uint32) {
	t.Helper()
	v, field := flightFixture(t)
	v.Power = 6
	v.motion.Wait = migrationRest
	loss := at(0, 0) + nextLand
	row, ok := v.disk(loss)
	if !ok {
		t.Fatal("missing second island")
	}
	for _, id := range row {
		v.Cells[id] = &Cell{HP: Armor, Source: loss, Hit: -2}
	}
	h := v.addHeart(loss, 1)
	h.Home = loss
	v.motion.found(loss, loss, 0)
	v.markCore(h)
	v.partition()
	if !v.Enclose(loss).Killed || v.Hearts[loss] != nil {
		t.Fatal("the attacked heart survived")
	}
	return v, field, loss
}

func TestDispersalReplacesALossWithAPaidYoungHeartElsewhere(t *testing.T) {
	v, ground, loss := fallenColony(t)
	v.event.settings.Automatic = false
	v.Step(10)
	if v.motion.dispersal.Pending || v.motion.dispersal.Next <= v.Beat || len(v.Hearts) != 3 || v.Cells[loss] != nil {
		t.Fatalf("unexpected recovery after loss: %+v", v.motion.dispersal)
	}
	var bud uint32
	for id, c := range v.Cells {
		if id >= nextLand {
			t.Fatal("regrew the colony the players cleared")
		}
		if c.Investment > 0 {
			if bud != 0 || c.Investment != reclaimed {
				t.Fatal("one loss funded multiple buds or minted energy")
			}
			bud = id
		}
	}
	if bud == 0 {
		t.Fatal("no remote bud")
	}
	holder := v.Hearts[v.Cells[bud].Source]
	saved := v.Checkpoint()
	got, err := Restore(ground, 8000, saved)
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []*Invasion{v, got} {
		groups, _ := run.partition()
		run.prepareColonies(groups)
		if run.disperse(groups) != nil {
			t.Fatal("spent the same loss twice")
		}
		before := run.Hearts[holder.Tile].Reserve
		run.Beat++
		for _, g := range groups {
			if g.heart.Tile == holder.Tile {
				// A routine repair order must not starve a nearly paid birth.
				g.bypass.first = at(12, 0)
				run.tend(g)
			}
		}
		child := run.Hearts[bud]
		if child == nil || child.Level != firstLevel || child.Reserve != Gestation || child.Home != holder.Home || run.Hearts[holder.Tile].Reserve != before-broodPayment {
			t.Fatalf("incorrect parent debit or replacement: %+v", child)
		}
	}
	saved.Motion.Dispersal.Loss = 9000
	if _, err := Restore(ground, 8000, saved); !errors.Is(err, ErrCheckpoint) {
		t.Fatal("accepted off-world loss")
	}
}

func TestDispersalNeedsTissueRoomAndAQuietParent(t *testing.T) {
	for _, tc := range []string{"stripped", "nearby", "young", "hit", "contained", "paused", "braking", "idle", "crowded", "expired", "cooldown", "flight", "settling"} {
		t.Run(tc, func(t *testing.T) {
			v, _, loss := fallenColony(t)
			if tc == "stripped" {
				for id := range v.Cells {
					if id >= nextLand {
						delete(v.Cells, id)
					}
				}
			}
			v.retract()
			groups, _ := v.partition()
			v.prepareColonies(groups)
			switch tc {
			case "nearby":
				v.motion.dispersal.Loss = at(0, 0)
			case "contained":
				v.event.settings.Contain = true
			case "paused":
				v.event.settings.Paused = true
			case "braking":
				v.event.response = Braking
			case "idle":
				v.Power = 0
			case "expired":
				v.Beat += activityBeats
			case "cooldown":
				v.motion.dispersal.Next = v.Beat + 1
			case "flight":
				v.motion.Flight = Flight{From: at(0, 0), To: loss, Remaining: FlightBeats}
			case "settling":
				v.motion.settleUntil = v.Beat + 1
			}
			for _, g := range groups {
				switch tc {
				case "young":
					g.heart.Level = firstLevel
				case "hit":
					g.heart.Wounded = v.Beat
				case "crowded":
					g.colony.size = g.colony.hearts * broodSize
				}
			}
			if v.disperse(groups) != nil || v.Cells[loss] != nil {
				t.Fatal("unexpected replacement")
			}
		})
	}
}

func TestSettlementLastsThroughRestartAndExpiresOnTheSameBeat(t *testing.T) {
	v, ground := flightFixture(t)
	// Automatic braking can change the rate just after the landing.
	v.event.settings.Automatic = false
	f := takeOff(t, v)
	if !v.settling() {
		t.Fatal("flight did not reserve the replacement")
	}
	v.motion.dispersal = dispersal{Loss: at(11, 0), At: v.Beat, Pending: true}
	for range f.Remaining {
		v.Step(10)
	}
	if v.motion.dispersal.Pending {
		t.Fatal("the same loss could pay for both a landing and a bud")
	}
	until := v.motion.settleUntil
	if v.Hearts[f.To] == nil || until != v.Beat+v.settlementBeats(matureSize) || until <= v.Beat {
		t.Fatalf("wrong settlement deadline %d at beat %d", until, v.Beat)
	}
	s := v.Checkpoint()
	resumed, err := Restore(ground, 8000, s)
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []*Invasion{v, resumed} {
		run.event.settings.Paused = true
		run.Beat = until - 1
		run.Step(0)
		if !run.settling() || run.Beat != until-1 {
			t.Fatal("pause or reload shortened settlement")
		}
		run.event.settings.Paused = false
		run.Step(10)
		if run.settling() {
			t.Fatal("settlement did not expire")
		}
	}
	for _, invalid := range []int{-1, s.Beat + landingCost(matureSize) + matureCapacity + 1} {
		s.Motion.SettleUntil = invalid
		if _, err := Restore(ground, 8000, s); !errors.Is(err, ErrCheckpoint) {
			t.Fatalf("accepted settlement deadline %d", invalid)
		}
	}
	s.Motion.SettleUntil = 0 // An existing save predates settlement.
	if old, err := Restore(ground, 8000, s); err != nil || old.settling() {
		t.Fatalf("legacy migration did not resume normally: %v", err)
	}
}

func TestSettlementCostsAndInterruptedFlight(t *testing.T) {
	v, _ := flightFixture(t)
	v.Power = 0
	if v.settlementBeats(matureSize) != 360 || v.settlementBeats(compactSize) != 306 {
		t.Fatal("unexpected maximum settlement time")
	}
	v.Power = v.Rules.Typical
	if v.settlementBeats(matureSize) != 125 || v.settlementBeats(compactSize) != 107 {
		t.Fatal("settlement did not scale with footprint and income")
	}
	takeOff(t, v)
	v.motion.abort()
	if v.settling() {
		t.Fatal("a cancelled flight charged a settlement period")
	}
}

func TestSettlingReleasesOneExtraRingOfOrdinaryTissue(t *testing.T) {
	v, _ := flightFixture(t)
	v.motion.settleUntil = v.Beat + 1
	neighbour, embryo := at(4, 0), at(-4, 0)
	v.markCore(v.addHeart(neighbour, 25))
	v.Cells[embryo].Investment = 5
	v.release(at(0, 0))
	v.retract()
	if v.Cells[at(0, 4)] != nil || v.Cells[at(0, 5)] == nil || v.Hearts[neighbour] == nil || v.Cells[embryo] == nil {
		t.Fatal("wrong settlement radius or lost a living heart or embryo")
	}
}

func TestDispersalCanBeInterruptedAndCannotRestartAnExtinctInvasion(t *testing.T) {
	v, _, _ := fallenColony(t)
	v.event.settings.Automatic = false
	v.Step(10)
	for id, c := range v.Cells {
		if c.Investment != 0 {
			for v.Cells[id] != nil {
				v.Enclose(id)
			}
		}
	}
	v.Step(10)
	if len(v.Hearts) != 3 {
		t.Fatal("a cut bud survived")
	}
	for _, id := range v.Centres() {
		v.drain(v.Hearts[id], matureCapacity)
	}
	v.Step(10)
	if len(v.Hearts) != 0 || len(v.Cells) != 0 {
		t.Fatal("a lost colony resurrected the invasion")
	}
}

// The opening overlay may report a site as open even though the
// underlying terrain still has defenders. They must cost full price.
type guardedLanding struct{ migrationField }

func (guardedLanding) LandingSite(uint32) Site { return Protected }

func TestDispersalPaysForAreaInsteadOfArmourOnlyOnQuietFronts(t *testing.T) {
	for _, mode := range []string{"quiet", "traffic", "expired", "local", "shielded", "established", "settling"} {
		t.Run(mode, func(t *testing.T) {
			v, field, loss := fallenColony(t)
			v.retract()
			if mode != "established" {
				// Four rings leave each heart below the two-heart threshold.
				_, near := routes(field, v.Centres(), 4)
				for id := range v.Cells {
					if _, ok := near[id]; !ok {
						delete(v.Cells, id)
					}
				}
			}
			switch mode {
			case "settling":
				v.motion.settleUntil = v.Beat + 1
			case "shielded":
				v.motion.ground = guardedLanding{field}
			case "traffic":
				v.ObserveSites([]uint32{at(0, 0)}, 8000)
			case "expired":
				v.Beat += activityBeats
			case "local":
				v.motion.dispersal.Loss = at(0, 0)
			}
			groups, _ := v.partition()
			v.prepareColonies(groups)
			g := groups[0]
			if (len(g.cells) >= broodSize) != (mode == "established") {
				t.Fatalf("unexpected territory of %d tiles", len(g.cells))
			}
			h := g.heart
			h.Reserve = matureReserve + Armor
			before := len(v.Cells)
			v.tend(g)
			want, hp := 1, Armor
			if mode == "quiet" {
				want, hp = Armor, 1
			}
			if len(v.Cells)-before != want || h.Reserve != matureReserve {
				t.Fatalf("grew by %d, reserve %d after loss %d", len(v.Cells)-before, h.Reserve, loss)
			}
			for _, c := range v.Cells {
				if c.Born == v.Beat && (c.HP != hp || c.Thin != (hp == 1)) {
					t.Fatalf("unexpected tissue: %+v", c)
				}
			}
		})
	}
}

func TestDispersalNeverFundsAnUnboundedChainOfBirths(t *testing.T) {
	v, _, _ := fallenColony(t)
	v.retract()
	groups, _ := v.partition()
	v.prepareColonies(groups)
	if v.disperse(groups) == nil {
		t.Fatal("no initial investment")
	}
	first := v.motion.dispersal.Next
	v.motion.dispersal.Pending = true
	v.Beat++
	if v.disperse(groups) != nil || v.motion.dispersal.Next != first {
		t.Fatal("a second kill reset the shared recovery clock")
	}
}

func TestDispersalSpendsAlliesSurplusOnlyOnAnActualLanding(t *testing.T) {
	v, _ := flightFixture(t)
	v.motion.dispersal = dispersal{Loss: at(11, 0), At: v.Beat}
	for _, h := range v.Hearts {
		if h.Tile != at(0, 0) {
			// Enough for the normal 144-unit pledge between two helpers
			// only if each uses the lower emergency reserve.
			h.Reserve = matureReserve + seedEnergy
		}
	}
	f := takeOff(t, v)
	for range f.Remaining {
		for _, h := range v.Hearts {
			if h.Tile != f.From && h.Reserve < matureReserve+seedEnergy {
				t.Fatal("spent a pledge before the spore landed")
			}
		}
		v.Step(1)
	}
	if v.motion.Wait != WindowBeats || v.Hearts[f.To] == nil || v.Hearts[f.To].Reserve != seedEnergy+seedAid {
		t.Fatal("lost the shorter rest or changed the landing budget")
	}
	for _, h := range v.Hearts {
		if h.Tile != f.From && h.Tile != f.To && (h.Reserve < matureReserve || h.Reserve >= seedEnergy) {
			t.Fatalf("incorrect reserve after a landing: %d", h.Reserve)
		}
	}
}
