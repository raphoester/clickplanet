//go:build testing && voidsim

package world

import (
	"testing"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
)

func balanceWorld(t *testing.T) *Front {
	t.Helper()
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
	return base
}

// Opt-in balance experiment. Use the shipped map, the real controls and
// the same click accounting as live play. Geography varies, the script
// does not. This is a sensitivity test, not a population forecast.
func TestHeartDistribution(t *testing.T) {
	base := balanceWorld(t)
	for _, site := range []struct {
		region   string
		lat, lon float64
	}{
		{"Kansas", 39, -98},
		{"Sofia", 42.67, 23.3},
		{"Fujian", 26.68, 117.9},
	} {
		origin := base.resolve(0, &cpterrain.Pin{Latitude: site.lat, Longitude: site.lon}).tile
		if origin == 0 {
			t.Fatal(site.region)
		}
		for _, sim := range []struct {
			profile                          string
			minutes, clicks, raidEvery, bank int
		}{
			{"quiet", 360, 3, 0, 0},
			{"active", 90, 15, 0, 0},
			{"raids", 90, 15, 5, 120},
			{"focus", 90, 15, 2, 180},
			{"mixed", 90, 0, 4, 150},
			{"sustained", 360, 15, 0, 0},
			{"overnight", 720, 3, 4, 150},
		} {
			// The long stress runs use the same geography.
			if (sim.profile == "sustained" || sim.profile == "overnight") && site.region != "Kansas" {
				continue
			}
			t.Run(site.region+"/"+sim.profile, func(t *testing.T) {
				f := *base
				if err := f.Erupt(opening, origin); err != nil {
					t.Fatal(err)
				}
				const minute = int(time.Minute / organism.Period)
				var strikes, kills, first, moves, landings int
				var attack raid
				locations := make(map[*organism.Heart]uint32)
				for beat := 1; beat <= sim.minutes*minute; beat++ {
					// Intermittent fighting for 90 minutes on either side of
					// nine quiet hours. A wave can finish after the lull begins.
					night := sim.profile == "overnight"
					quietHours := night && beat > 90*minute && beat <= 630*minute
					if !quietHours && sim.raidEvery > 0 && beat%(sim.raidEvery*minute) == 0 {
						attack.start(&f, sim.bank)
					}
					// Raid clicks replace ordinary clicks in the same budget.
					clicks := sim.clicks
					if sim.profile == "mixed" || night && !quietHours {
						// Two-minute cycles: 30s busy, 60s moderate, 15s low,
						// then 15s with no accepted clicks.
						pace := [...]int{24, 24, 7, 7, 7, 7, 3, 0}
						clicks = pace[((beat-1)/(minute/4))%len(pace)]
					}
					paid, dead := attack.spend(&f, clicks)
					strikes += paid
					kills += dead
					trip := f.invasion.Migration()
					f.Beat(clicks - paid)
					v := f.invasion
					if trip.To != 0 && v.Hearts[trip.To] != nil {
						landings++
					}
					for id, h := range v.Hearts {
						if old := locations[h]; old != 0 && old != id {
							moves++
						}
						locations[h] = id
					}
					if first == 0 && v.Migration().From != 0 {
						first = beat
					}
					if f.Active() && beat%minute != 0 {
						continue
					}
					if f.Active() {
						switch beat / minute {
						case 1, 5, 15, 30, 45, 60, 90, 120, 180, 240, 300, 360, 480, 600, 630, 660, 690, 720:
						default:
							continue
						}
					}
					levels := v.HeartsByLevel()
					var counted int
					for _, n := range levels {
						counted += int(n)
					}
					if counted != len(v.Hearts) {
						t.Fatalf("invalid distribution %v for %d hearts", levels, len(v.Hearts))
					}
					t.Logf("distribution %s %s %d %d %d %d %d %v moves=%d landings=%d fronts=%d",
						site.region, sim.profile, beat, len(v.Cells), strikes, kills, first, levels, moves, landings, len(v.Colonies()))
					if !f.Active() {
						break
					}
				}
			})
		}
	}
}

func TestHeartTurnover(t *testing.T) {
	runHeartTurnover(t, 90)
}

// An older network has many more energy donors and can launch repeatedly.
// The shorter rehearsal alone misses growth under sustained attacks.
func TestEstablishedHeartTurnover(t *testing.T) {
	runHeartTurnover(t, 270)
}

// Every profile begins with the same invasion. Count identities instead
// of map positions so moving a heart cannot look like replacing it.
func runHeartTurnover(t *testing.T, warmupMinutes int) {
	t.Helper()
	const minute = int(time.Minute / organism.Period)
	const clicks = 10
	f := balanceWorld(t)
	origin := f.resolve(0, &cpterrain.Pin{Latitude: 39, Longitude: -98}).tile
	if err := f.Erupt(opening, origin); err != nil {
		t.Fatal(err)
	}
	for range warmupMinutes * minute {
		f.Beat(clicks)
	}
	if !f.Active() || len(f.invasion.Hearts) < 2 {
		t.Fatal("no established colony to attack")
	}
	state := f.Save()
	for _, profile := range []struct {
		name         string
		active, rest int
	}{
		{"light", 20, 20},
		{"moderate", 30, 30},
		{"pressure", 35, 35},
		{"steady", 40, 40},
		{"waves", 80, 0},
		{"rush", 70, 70},
	} {
		t.Run(profile.name, func(t *testing.T) {
			if err := f.Rewind(state, opening); err != nil {
				t.Fatal(err)
			}
			v := f.invasion
			seen := make(map[*organism.Heart]bool)
			for _, h := range v.Hearts {
				seen[h] = true
			}
			initial, area := len(seen), len(v.Cells)
			checkRetreat := profile.active == profile.rest && (profile.active == 35 || profile.active == 40)
			var attack raid
			var strikes, kills, landings, remainder int
			arrivals := make(map[uint32]bool)
			for beat := 1; beat <= 180*minute && f.Active(); beat++ {
				percent := profile.active
				if (beat-1)/(10*minute)%2 == 1 {
					percent = profile.rest
				}
				// Carry the fractional budget (35% alternates three and four
				// strikes) and spend the rest of a lethal volley on the next heart.
				remainder += percent * clicks
				want, paid := remainder/100, 0
				remainder %= 100
				for paid < want {
					if attack.left == 0 || v.Hearts[attack.target] == nil {
						attack.start(f, clicks*180*minute)
					}
					n, dead := attack.spend(f, want-paid)
					if n == 0 {
						break
					}
					paid += n
					kills += dead
				}
				strikes += paid
				to := v.Migration().To
				f.Beat(clicks - paid)
				if to != 0 && v.Hearts[to] != nil {
					arrivals[to] = true
					landings++
				}
				originals, abroad := 0, 0
				for _, h := range v.Hearts {
					if _, ok := seen[h]; !ok {
						seen[h] = false
					}
					if seen[h] {
						originals++
					}
					if arrivals[h.Home] {
						abroad++
					}
				}
				if beat%(30*minute) == 0 || !f.Active() {
					t.Logf("%s beat=%d initial=%d hearts=%d originals=%d births=%d kills=%d strikes=%d share=%.2f%% landings=%d atNewSites=%d initialArea=%d area=%d",
						profile.name, beat, initial, len(v.Hearts), originals, len(seen)-initial, kills, strikes,
						100*float64(strikes)/float64(beat*clicks), landings, abroad, area, len(v.Cells))
				}
				if checkRetreat && beat == 60*minute {
					if len(v.Cells) >= area || len(v.Hearts) > initial || len(seen) == initial {
						t.Errorf("expected retreat with replacement at %d%%: %d → %d tiles, %d → %d hearts, %d births",
							percent, area, len(v.Cells), initial, len(v.Hearts), len(seen)-initial)
					}
				}
			}
			// A large network should still put up a fight while losing area.
			if checkRetreat && initial >= 100 && strikes < profile.active*clicks*60*minute/100 {
				t.Error("established invasion could not sustain one hour of raids")
			}
		})
	}
}

// One coordinated wave targets the highest level heart, approaching from
// its nearest exposed hexes. Choose the lowest heart ID on ties. No privileged hits,
// bonus damage, shields or advance knowledge of future landings.
type raid struct {
	target uint32
	order  []uint32
	left   int
}

func (r *raid) start(f *Front, budget int) {
	v := f.invasion
	level := 0
	r.target = 0
	for _, id := range v.Centres() {
		if h := v.Hearts[id]; h.Level > level {
			r.target, level = id, h.Level
		}
	}
	if r.target == 0 {
		r.left = 0
		return
	}
	r.left = budget
	if !r.approach(f) {
		r.left = 0
	}
}

// Find a legal entrance even to a deep interior heart. Follow living
// land to the first exposed tile, never an arbitrary search radius or
// a nearer opening in an unrelated colony across the water.
func (r *raid) approach(f *Front) bool {
	r.order = append(r.order[:0], r.target)
	seen := cpcolls.NewSet[uint32]()
	seen.Add(r.target)
	for i := 0; i < len(r.order); i++ {
		if _, ok := f.Target(r.order[i]); ok {
			return true
		}
		for _, n := range f.board.Neighbours(r.order[i]) {
			if !seen.Contains(n) && f.Covered(n) {
				r.order = append(r.order, n)
				seen.Add(n)
			}
		}
	}
	return false
}

func (r *raid) spend(f *Front, clicks int) (paid, kills int) {
	for paid < clicks && r.left > 0 {
		if f.invasion.Hearts[r.target] == nil {
			r.left = 0
			break
		}
		hit := false
		for _, id := range r.order {
			if target, ok := f.Target(id); ok {
				result := f.Strike(target, func() bool { return true })
				if result.Hit {
					paid++
					r.left--
					if result.Killed {
						kills++
					}
					hit = true
					break
				}
			}
		}
		if !hit && !r.approach(f) {
			r.left = 0
		}
	}
	return paid, kills
}
