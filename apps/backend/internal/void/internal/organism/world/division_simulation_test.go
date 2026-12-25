//go:build testing && voidsim

package world

import (
	"slices"
	"testing"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
)

// Start with one established body. Keep other continents closed only
// during warmup, then let the live strategy choose its own launch time,
// donors and landing. No production checkpoint or scripted teleport.
func TestGroupMigrationOnEarth(t *testing.T) {
	const minute = int(time.Minute / organism.Period)
	f := balanceWorld(t)
	origin := f.resolve(0, &cpterrain.Pin{Latitude: 39, Longitude: -98}).tile
	local := true
	f.board.Protected = func(id uint32) bool {
		return local && f.board.Proximity(id, origin) < .9922
	}
	if err := f.erupt(opening, origin, 0, true); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 120*minute && len(f.invasion.Hearts) < 40; i++ {
		f.Beat(10)
	}
	local = false
	t.Logf("warmup %d beats / %d hearts / %d tiles", f.invasion.Beat, len(f.invasion.Hearts), len(f.invasion.Cells))
	var site uint32
	for range 60 * minute {
		flight := f.invasion.Migration()
		var before map[uint32]organism.Tissue
		if flight.Remaining == 1 && f.invasion.SeedWindow().MovingHearts > 0 {
			before = make(map[uint32]organism.Tissue, len(f.invasion.Cells))
			for id := range f.invasion.Cells {
				before[id] = f.invasion.Tissue(id)
			}
		}
		f.Beat(6)
		w := f.invasion.SeedWindow()
		if w.MovingHearts != 0 && w.LandedFrom != 0 {
			site = flight.To
			checkGroupPatch(t, f, before, site)
			break
		}
	}
	if site == 0 {
		t.Fatal("no group landing")
	}
	count := func() (hearts, area int) {
		for _, h := range f.invasion.Hearts {
			if h.Home == site {
				hearts++
			}
		}
		for _, c := range f.invasion.Cells {
			if h := f.invasion.Hearts[c.Source]; h != nil && h.Home == site {
				area++
			}
		}
		return hearts, area
	}
	if hearts, area := count(); hearts != 10 || area != 190 {
		t.Fatalf("arrival %d hearts on %d tiles", hearts, area)
	}
	state := f.Save()
	data, err := Encode(&state)
	if err != nil {
		t.Fatal(err)
	}
	reset := func(t *testing.T) {
		t.Helper()
		reloaded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Rewind(reloaded, opening); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("single_attacker", func(t *testing.T) {
		reset(t)
		// One raider spends 301 direct hits in six minutes, targeting
		// the weakest surviving heart. Other clicks feed world activity.
		// Track identities so a relocation cannot count as a birth.
		const hits, duration = 301, 6 * minute
		v := f.invasion
		abroad := make(map[*organism.Heart]bool)
		for _, h := range v.Hearts {
			if h.Home != site {
				abroad[h] = true
			}
		}
		for range minute {
			f.Beat(12)
		}
		var a raid
		var paid, aid, arrivals int
		for beat := 1; beat <= duration; beat++ {
			spent := attackLanding(f, site, &a, beat*hits/duration-paid)
			paid += spent
			f.Beat(12 - spent)
			for _, h := range v.Hearts {
				if h.Home != site {
					continue
				}
				if h.RemoteAid {
					aid += int(h.Aid)
				}
				if abroad[h] {
					arrivals++
					delete(abroad, h)
				}
			}
		}
		alive, area := count()
		t.Logf("%d direct hits, %d incoming energy, %d reinforcements, %d hearts on %d tiles", paid, aid, arrivals, alive, area)
		if paid != hits || aid == 0 || arrivals == 0 || alive == 0 || alive >= 10+arrivals {
			t.Fatal("expected a successful breach and a surviving reinforced flank")
		}
	})
	t.Run("distribution", func(t *testing.T) {
		reset(t)
		// Track the original region even if hearts change home, die,
		// or split up. A falling percentage alone could be dilution.
		region := func() int {
			tiles := 0
			for id := range f.invasion.Cells {
				if f.board.Proximity(id, origin) >= .9922 {
					tiles++
				}
			}
			return tiles
		}
		start, total := region(), len(f.invasion.Cells)
		for elapsed := 1; elapsed <= 120*minute; elapsed++ {
			f.Beat(6)
			if elapsed%(10*minute) != 0 {
				continue
			}
			local, world := region(), len(f.invasion.Cells)
			t.Logf("%d minutes, %d of %d tiles in the original region", elapsed/minute, local, world)
			if local < start && world >= total && 10*local <= 6*world {
				return
			}
		}
		t.Fatalf("no redistribution from %d/%d, now %d/%d", start, total, region(), len(f.invasion.Cells))
	})
	for _, run := range []struct {
		name   string
		attack int
	}{{"five_minutes", 5 * minute}, {"continuous", 15 * minute}} {
		t.Run(run.name, func(t *testing.T) {
			reset(t)
			// Four players, 60 starting clicks each, 0.4/s refill and
			// six clicks per beat each. Units in the bank are tenths.
			bank, paid, afterRaid := 2400, 0, 0
			var a raid
			for range 10 {
				f.Beat(4)
			}
			for beat := 1; beat <= 15*minute; beat++ {
				if beat <= run.attack {
					bank = min(2400, bank+24)
					spent := attackLanding(f, site, &a, min(bank/10, 24))
					bank -= spent * 10
					paid += spent
				}
				f.Beat(4)
				if w := f.invasion.SeedWindow(); w.MovingHearts != 0 && w.LandedFrom != 0 && beat+10 < 10*minute {
					t.Fatal("sent a second group during the ten-minute cooldown")
				}
				hearts, area := count()
				if beat == 5*minute || beat == 15*minute || hearts == 0 {
					t.Logf("after %d beats / %d clicks / %d hearts / %d tiles", beat, paid, hearts, area)
				}
				if beat == 5*minute {
					if paid == 0 || hearts >= 10 {
						t.Fatalf("the raid should have broken through by now, %d hits, %d hearts", paid, hearts)
					}
					afterRaid = area
				}
				if hearts == 0 {
					if beat <= 5*minute || run.attack == 5*minute {
						t.Fatalf("group wiped out after %d beats and %d hits", beat, paid)
					}
					return
				}
				if beat == 15*minute {
					if run.attack > 5*minute {
						t.Fatalf("%d survivors after 15 minutes under continuous fire", hearts)
					}
					if area <= afterRaid {
						t.Fatalf("survivors failed to resume growth during respite, %d → %d", afterRaid, area)
					}
				}
			}
		})
	}
}

// Make sure the live map can reproduce the transfer with a single
// incremental patch, even if ordinary growth also happened on this beat.
func checkGroupPatch(t *testing.T, f *Front, before map[uint32]organism.Tissue, site uint32) {
	t.Helper()
	d := f.Changes(before, nil)
	if d.SeedWindow.MovingHearts != 10 || d.SeedWindow.ColonyTiles != 190 || len(d.Freed) < 190 {
		t.Fatalf("incomplete landing patch: %+v, %d freed", d.SeedWindow, len(d.Freed))
	}
	moved, arrived := 0, 0
	for _, c := range d.Cells {
		h := f.invasion.Hearts[c.Source]
		if h == nil || h.Home != site {
			continue
		}
		if before[c.ID].ID != 0 {
			t.Fatalf("occupied destination tile %d", c.ID)
		}
		arrived++
		if c.Core == c.ID {
			if c.MovedFrom == 0 || before[c.MovedFrom].Core != c.MovedFrom || !slices.Contains(d.Freed, c.MovedFrom) {
				t.Fatalf("missing previous heart at %d", c.MovedFrom)
			}
			moved++
		}
	}
	if arrived != 190 || moved != 10 {
		t.Fatalf("map received %d tiles and %d hearts", arrived, moved)
	}
	if s := f.Status(); s.GroupRest != int(10*time.Minute/organism.Period) {
		t.Fatalf("admin recovery status %d beats", s.GroupRest)
	}
}

// Focus on one weakened heart until it falls. All strikes go through
// the normal exposure, armour and payment checks.
func attackLanding(f *Front, site uint32, a *raid, budget int) int {
	v := f.invasion
	paid := 0
	for paid < budget {
		if a.left == 0 || v.Hearts[a.target] == nil {
			var weakest *organism.Heart
			for _, h := range v.Hearts {
				if h.Home == site && (weakest == nil || h.Reserve < weakest.Reserve || h.Reserve == weakest.Reserve && h.Tile < weakest.Tile) {
					weakest = h
				}
			}
			if weakest == nil {
				break
			}
			a.target, a.left = weakest.Tile, 10000
			if !a.approach(f) {
				a.left = 0
				break
			}
		}
		n, _ := a.spend(f, budget-paid)
		if n == 0 {
			a.left = 0
			break
		}
		paid += n
	}
	return paid
}
