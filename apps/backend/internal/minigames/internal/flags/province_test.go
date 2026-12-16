package flags

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

type province struct {
	Name        string
	Spacing     float64
	Inside, Rim []float64
}

func (p province) world() []planes.WorldTile {
	world := make([]planes.WorldTile, 0, (len(p.Inside)+len(p.Rim))/2)
	add := func(pairs []float64, inside bool) {
		for k := 0; k < len(pairs); k += 2 {
			lat, lon := pairs[k]*math.Pi/180, pairs[k+1]*math.Pi/180
			point := planes.Vec3{X: math.Cos(lat) * math.Sin(lon), Y: math.Sin(lat), Z: math.Cos(lat) * math.Cos(lon)}
			world = append(world, planes.WorldTile{Point: point, Inside: inside})
		}
	}
	add(p.Inside, true)
	add(p.Rim, false)
	return world
}

func provinces(t testing.TB) []province {
	t.Helper()
	data, err := os.ReadFile("../planes/testdata/earth-2-provinces.json")
	require.NoError(t, err)
	var file struct{ Provinces []province }
	require.NoError(t, json.Unmarshal(data, &file))
	require.NotEmpty(t, file.Provinces)
	return file.Provinces
}

func TestTheOpeningRaceResolvesAtFirstReachOnRealProvinces(t *testing.T) {
	rules := DefaultRules()
	for _, p := range provinces(t) {
		t.Run(p.Name, func(t *testing.T) {
			t.Parallel()
			world := p.world()
			for countries := 2; countries <= 4; countries++ {
				for size := 1; size <= 5; size++ {
					match := fmt.Sprintf("%d countries of %d", countries, size)
					teams := make([]int, countries*size)
					for i := range teams {
						teams[i] = i % countries
					}
					ground, err := planes.NewGround(world, p.Spacing, len(teams), rules.TilesPerPlayer)
					require.NoError(t, err)
					// Exercise the classic central opening even on a crowded ground.
					b := newBattle(ground, teams, rules, uint64(10*countries+size), 1)
					s := b.State()
					assert.Equal(t, -1, s.Carrier, match)
					require.True(t, b.land(s.Hook), match)
					first := s.Pilots[0]
					radius := math.Hypot(first.X-s.Hook.X, first.Y-s.Hook.Y)
					assert.Greater(t, radius, rules.Reach+tether, match)
					for i, pilot := range s.Pilots {
						require.True(t, b.land(Point{pilot.X, pilot.Y}), match)
						assert.InDelta(t, radius, math.Hypot(pilot.X-s.Hook.X, pilot.Y-s.Hook.Y), 1e-9, match)
						for _, other := range s.Pilots[:i] {
							assert.Greater(t, math.Hypot(other.X-pilot.X, other.Y-pilot.Y), 1.5, match)
						}
					}
					ticks := int(math.Ceil((radius - rules.Reach) / (rules.Speed * Tick)))
					for step := 1; step < ticks; step++ {
						b.Step(Tick)
						require.Equal(t, -1, b.state.Carrier, match)
					}
					b.Step(Tick)
					require.NotEqual(t, -1, b.state.Carrier, match)
					for _, pilot := range b.state.Pilots {
						// Only a collision can displace a pilot from the neutral ring.
						if pilot.SpinUntil == 0 {
							assert.LessOrEqual(t, math.Hypot(pilot.X-s.Hook.X, pilot.Y-s.Hook.Y), rules.Reach+1e-9, match)
						} else {
							assert.Greater(t, pilot.SpinUntil, b.Time(), match)
							assert.True(t, b.land(pilot.point()), match)
						}
					}
					if len(teams) == 20 {
						checkCoast(t, b)
					}
				}
			}
		})
	}
}

// Let a full field fly on beyond the pickup, into the coast and lakes.
func checkCoast(t *testing.T, b *Battle) {
	t.Helper()
	for range 360 {
		b.Step(Tick)
		require.True(t, b.land(b.state.Hook))
		for i := range b.state.Pilots {
			if !b.land(b.state.Pilots[i].point()) {
				t.Fatalf("pilot %d left the main piece at %.3f s", i, b.Time())
			}
		}
	}
}

func TestAimingIntoACornerKeepsSlidingAndTheHookStaysOnLand(t *testing.T) {
	var square province
	square.Spacing = 0.1 * math.Pi / 180
	for y := -20; y <= 20; y++ {
		for x := -20; x <= 20; x++ {
			// A patch of contiguous world hexes with four straight edges.
			square.Inside = append(square.Inside, 0.1*float64(y)*math.Sqrt(3)/2, 0.1*(float64(x)+0.5*float64(y&1)))
		}
	}
	rules := DefaultRules()
	rules.Grace = rules.RoundSeconds
	g, err := planes.NewGround(square.world(), square.Spacing, 2, rules.TilesPerPlayer)
	require.NoError(t, err)
	for _, angle := range []float64{math.Pi / 4, 3 * math.Pi / 4, -math.Pi / 4, -3 * math.Pi / 4} {
		b := NewBattle(g, []int{0, 1}, rules, 31)
		b.Step(2)
		require.GreaterOrEqual(t, b.state.Carrier, 0)
		b.Command(b.state.Carrier, Command{Want: angle})
		b.Step(6)
		p := &b.state.Pilots[b.state.Carrier]
		start := Point{p.X, p.Y}
		far := 0.0
		for range 90 {
			b.Step(Tick)
			require.True(t, b.land(Point{p.X, p.Y}))
			require.True(t, b.land(b.state.Hook))
			require.LessOrEqual(t, math.Hypot(p.X-b.state.Hook.X, p.Y-b.state.Hook.Y), tether+1e-9)
			far = math.Max(far, math.Hypot(p.X-start.X, p.Y-start.Y))
		}
		assert.Greater(t, far, rules.Speed/2, "angle %.2f", angle)
	}
}

func crowded(t testing.TB) *Battle {
	t.Helper()
	rules := DefaultRules()
	for _, p := range provinces(t) {
		if p.Name == "Brokopondo" {
			g, err := planes.NewGround(p.world(), p.Spacing, 20, rules.TilesPerPlayer)
			require.NoError(t, err)
			teams := make([]int, 20)
			for i := range teams {
				teams[i] = i % 4
			}
			return NewBattle(g, teams, rules, 17)
		}
	}
	t.Fatal("Brokopondo is missing")
	return nil
}

func TestAReplayKeepsTheSameHooksPilotsAndScoresThroughSteals(t *testing.T) {
	a := crowded(t)
	b := NewBattle(a.field.Ground, a.teams, a.Rules(), 17)
	other := NewBattle(a.field.Ground, a.teams, a.Rules(), 18)
	assert.NotEqual(t, a.State().Pilots, other.State().Pilots)
	s := a.State()
	trails := make([][]Point, len(a.flags))
	held := make([]int, len(a.flags))
	var scores [4]Score
	steals := 0
	for tick := range 1200 {
		for i, p := range s.Pilots {
			flag := a.flags[i%len(a.flags)]
			want := math.Atan2(flag.Hook.Y-p.Y, flag.Hook.X-p.X)
			if a.carried(i) != nil {
				want = math.Sin(float64(tick)/30) * 3
			}
			cmd := Command{Seq: uint32(tick), Want: want}
			a.Command(i, cmd)
			b.Command(i, cmd)
		}
		a.Step(Tick)
		b.Step(Tick)
		previous := s
		s = a.State()
		for i, flag := range a.flags {
			old := previous.Carrier
			if i > 0 {
				old = previous.Additional[i-1].Carrier
			}
			if flag.Carrier < 0 {
				continue
			}
			if old != flag.Carrier {
				if old >= 0 {
					steals++
				}
				held[i] = 0
				trails[i] = trails[i][:0]
			}
			held[i]++
			require.Equal(t, held[i], flag.Streak)
			score := &scores[a.teams[flag.Carrier]]
			score.Ticks++
			score.Best = max(score.Best, held[i])
			trails[i] = append(trails[i], flag.Hook)
			trails[i] = trails[i][len(trails[i])-flag.TrailCount:]
			require.True(t, b.land(flag.Hook))
			if tick%30 == 0 || old != flag.Carrier {
				require.Equal(t, trails[i], b.flags[i].Trail)
			}
		}
		if tick%30 == 0 {
			require.Equal(t, s, b.State())
		}
	}
	assert.Greater(t, steals, 1)
	counted := 0
	for i, p := range s.Pilots {
		counted += p.Steals
		scores[a.teams[i]].Interceptions += p.Interceptions
	}
	assert.Equal(t, steals, counted)
	assert.Equal(t, scores[:], s.Scores)
	assert.Equal(t, Rank(a.State().Scores, 17), Rank(b.State().Scores, 17))
}

func BenchmarkCrowdedTickWithLongRibbon(b *testing.B) {
	match := crowded(b)
	match.rules.Grace = math.Inf(1)
	match.Step(119)
	b.ReportAllocs()
	for b.Loop() {
		// Keep the cost at the end of a two-minute possession, even across
		// benchmark runs of many more than 3,600 ticks.
		for _, flag := range match.flags {
			flag.Streak = 3400
		}
		for i := range match.state.Pilots {
			match.Command(i, Command{Want: float64(i) + math.Sin(match.Time()+float64(i))*2.5})
		}
		match.Step(Tick)
		match.State()
	}
	points := 0
	for _, flag := range match.flags {
		points += len(flag.Trail)
	}
	b.ReportMetric(float64(points), "points")
}
