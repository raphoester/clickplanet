package organism

import "testing"

func surroundedHeart(t *testing.T) (*Invasion, migrationField, *Heart) {
	t.Helper()
	v, field := flightFixture(t)
	for _, id := range []uint32{at(-9, 9), at(0, 9), at(9, -9), at(0, -9)} {
		h := v.addHeart(id, matureReserve*2)
		h.Mature, h.Home, h.Level = true, at(0, 0), broodLevel
		v.markCore(h)
	}
	h := v.Hearts[at(0, 0)]
	h.Level = firstLevel
	v.Power = 3
	v.event.startCombat(len(v.Cells), len(v.Hearts))
	return v, field, h
}

func suppliedTerritory(t *testing.T, v *Invasion, h *Heart) int {
	t.Helper()
	groups, fragments := v.partition()
	area, territory := 0, 0
	for _, g := range groups {
		area += g.territory()
		if g.heart == h {
			if len(g.edge) != 0 {
				t.Fatal("fixture is not landlocked")
			}
			territory = g.territory()
		}
	}
	for _, f := range fragments {
		area += len(f.cells)
	}
	if area != len(v.Cells) {
		t.Fatal("sponsorship counted the same tile twice", area, len(v.Cells))
	}
	shown := 0
	for id := range v.Cells {
		if v.Tissue(id).Source == h.Tile {
			shown++
		}
	}
	if shown != territory {
		t.Fatal("display and progression disagree", shown, territory)
	}
	return territory
}

func TestInteriorHeartPaysForOneRealTileAndLosesItOnACut(t *testing.T) {
	v, ground, heart := surroundedHeart(t)
	before := suppliedTerritory(t, v, heart)
	area := len(v.Cells)
	groups, _ := v.partition()
	v.secure(groups)
	v.relayGrowth(groups)
	if len(v.Cells) != area+1 || heart.Reserve != matureCapacity-Armor {
		t.Fatal("wrong area or debit", len(v.Cells), heart.Reserve)
	}
	if n := suppliedTerritory(t, v, heart); n != before+1 {
		t.Fatal(n, before)
	}
	var tile uint32
	for id, c := range v.Cells {
		if c.Sponsor == heart.Tile {
			if c.Source == heart.Tile || c.Core != 0 || c.HP != Armor || v.landSupport(id) < 2 {
				t.Fatal("bad front", id, c)
			}
			if seen := v.Tissue(id); seen.Source != heart.Tile || seen.LocalSource != c.Source || seen.LocalSource == 0 {
				t.Fatal("the inspection lost the physical heart or the paying heart", seen)
			}
			tile = id
		}
	}
	if tile == 0 {
		t.Fatal("missing paid tile")
	}
	after, err := Restore(ground, 8000, v.Checkpoint())
	if err != nil {
		t.Fatal(err)
	}
	if suppliedTerritory(t, after, after.Hearts[heart.Tile]) != before+1 {
		t.Fatal("lost the funded tile on restart")
	}
	v.release(tile)
	if suppliedTerritory(t, v, heart) != before {
		t.Fatal("kept the benefit of a liberated tile")
	}

	// The new tile and all seven hearts remain, but the centre is cut off.
	ring, walk := routes(ground, []uint32{heart.Tile}, 7)
	for _, id := range ring {
		if walk[id].depth == 7 {
			after.release(id)
		}
	}
	after.partition()
	if after.Cells[tile].Sponsor != 0 || after.Tissue(tile).LocalSource != 0 || after.Tissue(tile).Source == heart.Tile || after.Tissue(tile).Source == 0 {
		t.Fatal("the frontier must take over a severed purchase", after.Cells[tile])
	}
}

func TestInteriorHeartCanReachTheSameThresholdWithoutFreeXP(t *testing.T) {
	v, _, h := surroundedHeart(t)
	floor, cost := nextLevel(h.Level)
	before := suppliedTerritory(t, v, h)
	if before >= floor {
		t.Fatal("fixture already eligible", before)
	}
	for i := before; i < floor; i++ {
		v.Beat++
		groups, _ := v.partition()
		v.advanceLevels(groups)
		if h.Experience != 0 {
			t.Fatal("credited XP below threshold")
		}
		v.secure(groups)
		// Replenish just the three energy spent on the previous advance.
		h.Reserve = h.Capacity()
		v.event.bound(len(v.Cells))
		v.relayGrowth(groups)
	}
	if n := suppliedTerritory(t, v, h); n != floor {
		t.Fatal(n, floor)
	}
	groups, _ := v.partition()
	v.advanceLevels(groups)
	if h.Experience != floor {
		t.Fatal("wrong XP for the current territory", h.Experience)
	}
	h.Experience = cost - floor
	v.advanceLevels(groups)
	if h.Level != broodLevel || h.Experience != 0 {
		t.Fatal("did not promote", h)
	}
}

func TestInteriorGrowthRespectsEnergyDefenceAndControls(t *testing.T) {
	for _, test := range []struct {
		name  string
		block func(*Invasion, *Heart)
	}{
		{"no activity", func(v *Invasion, _ *Heart) { v.Power = 0 }},
		{"paused", func(v *Invasion, _ *Heart) { v.event.settings.Paused = true }},
		{"contained", func(v *Invasion, _ *Heart) { v.event.settings.Contain = true }},
		{"braking", func(v *Invasion, _ *Heart) { v.event.response = Braking }},
		{"defending", func(v *Invasion, _ *Heart) { v.event.response = Defending }},
		{"no room", func(v *Invasion, _ *Heart) { v.event.windowLimit = len(v.Cells) }},
		{"flight reserved", func(v *Invasion, h *Heart) {
			v.motion.Flight.From = h.Tile
			v.event.windowLimit = len(v.Cells) + matureSize
		}},
		{"wounded", func(v *Invasion, h *Heart) { h.Wounded = v.Beat }},
		{"saving", func(_ *Invasion, h *Heart) { h.Reserve-- }},
		{"nursery", func(_ *Invasion, h *Heart) { h.Nest = at(2, 0) }},
		{"blocked", func(v *Invasion, _ *Heart) {
			f := v.ground.(migrationField)
			for id := range f.links {
				if v.Cells[id] == nil {
					f.blocked.Add(id)
				}
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			v, _, h := surroundedHeart(t)
			groups, _ := v.partition()
			v.secure(groups)
			test.block(v, h)
			energy, size := h.Reserve, len(v.Cells)
			v.relayGrowth(groups)
			if energy != h.Reserve || size != len(v.Cells) {
				t.Fatalf("unexpected growth %d %d", h.Reserve, len(v.Cells))
			}
		})
	}
}
