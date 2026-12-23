//go:build testing && voidsim

package world

import (
	"fmt"
	"testing"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
)

// Hold ordinary activity and raids fixed, then move some of the same
// players to the other side. Everyone spends at the base regeneration
// rate. No opening burst, stockpiled bonuses or synthetic extra activity.
func TestSupportBalance(t *testing.T) {
	g, err := embedded.Shipped("earth-2")
	if err != nil {
		t.Fatal(err)
	}
	base, err := New(Board{World: true, Epoch: opening.Epoch, Ground: g, Read: func(id uint32) TileSnapshot {
		return TileSnapshot{ID: id, Settled: true}
	}}, organism.OutbreakRules())
	if err != nil {
		t.Fatal(err)
	}
	origin := base.resolve(0, &cpterrain.Pin{Latitude: 39, Longitude: -98}).tile
	if origin == 0 {
		t.Fatal("no origin")
	}
	const minute = int(time.Minute / organism.Period)
	for _, scenario := range []struct {
		players, allies, minutes, raidEvery int
	}{
		{12, 0, 45, 4},
		{12, 1, 45, 4},
		{12, 3, 45, 4},
		{12, 5, 45, 4},
		{11, 1, 45, 4},
		{9, 3, 45, 4},
		{7, 5, 45, 4},
		{5, 0, 45, 4},
		{4, 1, 45, 4},
		{25, 0, 45, 4},
		{20, 5, 45, 4},
		{12, 0, 120, 0},
		{12, 3, 120, 0},
	} {
		t.Run(fmt.Sprintf("flags%d_support%d_raid%d", scenario.players, scenario.allies, scenario.raidEvery), func(t *testing.T) {
			f := *base
			if err := f.Erupt(opening, origin); err != nil {
				t.Fatal(err)
			}
			var attack raid
			var normal, tokens, advances, strikes, kills, rateSum, beats int
			for beat := 1; beat <= scenario.minutes*minute; beat++ {
				if scenario.raidEvery > 0 && beat%(scenario.raidEvery*minute) == 0 {
					attack.start(&f, 120)
				}
				// 0.4 normal clicks per second, or three every five pulses.
				normal += 3 * scenario.players
				clicks := normal / 5
				normal %= 5
				paid, dead := attack.spend(&f, clicks)
				strikes += paid
				kills += dead
				cost, left, _ := f.Advances()
				if cost > 0 {
					tokens += 3 * scenario.allies
					for tokens >= 5*cost && left > 0 {
						id := supportSite(&f)
						if id == 0 {
							break
						}
						if !f.ReplayAdvance(id) {
							t.Fatal("rejected advance", id)
						}
						advances++
						tokens -= 5 * cost
						left--
					}
					tokens = min(tokens, 5*60*scenario.allies)
				}
				f.Beat(clicks - paid)
				v := f.invasion
				if cost > 0 {
					rateSum += v.Regulation().Effective
					beats++
				}
				if !f.Active() || beat == scenario.minutes*minute || beat == 30*minute || beat == 90*minute {
					full, xp := 0, 0
					for _, h := range v.Hearts {
						if h.Reserve == h.Capacity() {
							full++
						}
						if h.Experience > 0 {
							xp++
						}
					}
					t.Logf("t=%dm normal=%d allies=%d raid=%d area=%d paid=%d kills=%d built=%d effective=%d full=%d xp=%d levels=%v", beat/minute, scenario.players, scenario.allies, scenario.raidEvery, len(v.Cells), strikes, kills, advances, rateSum/max(1, beats), full, xp, v.HeartsByLevel())
					if !f.Active() {
						break
					}
				}
			}
		})
	}
}

// Choose a sheltered, legal land tile. The board in this experiment has
// no hidden defences. Prefer the lowest id to make runs reproducible.
func supportSite(f *Front) uint32 {
	v := f.invasion
	var target uint32
	best := 0
	for id := range v.Cells {
		for _, n := range f.board.Neighbours(id) {
			if v.Cells[n] != nil || v.Freed[n] == v.Beat || f.board.Site(n) == organism.Protected {
				continue
			}
			score := 0
			for _, near := range f.board.Neighbours(n) {
				if v.Cells[near] != nil {
					score++
				}
			}
			if score > best || score == best && n < target {
				target, best = n, score
			}
		}
	}
	return target
}
