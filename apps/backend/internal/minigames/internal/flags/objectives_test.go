package flags

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

func TestEachCountryIsDealtEvenlyAcrossOpenSitesOnRealProvinces(t *testing.T) {
	rules := DefaultRules()
	for _, province := range provinces(t) {
		t.Run(province.Name, func(t *testing.T) {
			t.Parallel()
			for _, test := range []struct{ pilots, countries, flags int }{
				{6, 2, 1}, {7, 2, 2}, {12, 3, 2}, {13, 3, 3}, {16, 4, 3}, {18, 4, 3}, {19, 4, 4}, {20, 4, 4},
			} {
				label := fmt.Sprintf("%d pilots", test.pilots)
				teams := make([]int, test.pilots)
				for i := range teams {
					teams[i] = i % test.countries
				}
				ground, err := planes.NewGround(province.world(), province.Spacing, test.pilots, rules.TilesPerPlayer)
				require.NoError(t, err)
				b := NewBattle(ground, teams, rules, 347)
				require.Len(t, b.flags, test.flags, label)
				require.Len(t, b.State().Additional, test.flags-1, label)
				sites := make([]Point, test.flags)
				seats := make([]int, test.flags)
				perTeam := make([][]int, test.countries)
				for team := range perTeam {
					perTeam[team] = make([]int, test.flags)
				}
				for i, flag := range b.flags {
					require.Equal(t, -1, flag.Carrier, label)
					require.True(t, b.land(flag.Hook), label)
					sites[i] = flag.Hook
				}
				radii := make([]float64, test.flags)
				for i, pilot := range b.state.Pilots {
					require.True(t, b.land(pilot.point()), label)
					site, distance := 0, math.Inf(1)
					for k, hook := range sites {
						if d := math.Sqrt(distance2(hook, pilot.point())); d < distance {
							site, distance = k, d
						}
					}
					if seats[site] == 0 {
						radii[site] = distance
					}
					require.Greater(t, distance, rules.Reach+tether, label)
					require.InDelta(t, radii[site], distance, 1e-9, label)
					require.InDelta(t, 0, wrap(pilot.Heading-math.Atan2(sites[site].Y-pilot.Y, sites[site].X-pilot.X)), 1e-9, label)
					seats[site]++
					perTeam[teams[i]][site]++
					for _, other := range b.state.Pilots[:i] {
						require.Greater(t, distance2(pilot.point(), other.point()), collision*collision, label)
					}
				}
				assert.LessOrEqual(t, slices.Max(seats)-slices.Min(seats), 1, label)
				for _, counts := range perTeam {
					require.LessOrEqual(t, slices.Max(counts)-slices.Min(counts), 1, label)
				}
				for i, hook := range sites {
					for j, other := range sites[:i] {
						require.Greater(t, math.Sqrt(distance2(hook, other)), radii[i]+radii[j], label)
					}
				}
				b.Step(3)
				seen := make([]bool, test.pilots)
				for _, flag := range b.flags {
					require.GreaterOrEqual(t, flag.Carrier, 0, label)
					require.False(t, seen[flag.Carrier], label)
					seen[flag.Carrier] = true
				}
			}
		})
	}
}

// Two well separated rings, with stationary pilots for exact contests.
func twoRings(t testing.TB) *Battle {
	t.Helper()
	rules := DefaultRules()
	rules.Speed = 0
	b := NewBattle(arena(t, 12000), []int{0, 0, 0, 1, 1, 1, 2}, rules, 19)
	b.flags[0].Hook, b.flags[1].Hook = Point{X: -20}, Point{X: 20}
	for i := range b.state.Pilots {
		b.state.Pilots[i] = Pilot{X: -18 + 5*float64(i), Y: 26}
	}
	return b
}

func TestTheSecondFlagCanStartFirstAndSetTheRecordForItsTeam(t *testing.T) {
	b := twoRings(t)
	s := &b.state
	s.Pilots[1] = Pilot{X: 20}
	b.Step(10 * Tick)
	require.Equal(t, -1, s.Carrier)
	require.Equal(t, 1, s.Additional[0].Carrier)
	assert.Equal(t, Score{Ticks: 10, Best: 10}, s.Scores[0])
	b.placeSupplies()
	require.NotEmpty(t, s.Shields)
	assert.Positive(t, s.Shields[0].X)
	s.Pilots[0] = Pilot{X: -20}
	b.Step(6 * Tick)
	require.Equal(t, 0, s.Carrier)
	assert.Equal(t, Score{Ticks: 22, Best: 16}, s.Scores[0])
	assert.Less(t, s.Additional[0].SafeUntil, s.SafeUntil)
	assert.Greater(t, s.Additional[0].HalfWidth, s.HalfWidth)
	best := b.StartState().Additional[0].Trail
	assert.Equal(t, best, b.BestTrail(0))

	s.Additional[0].SafeUntil = b.Time() + Tick
	s.Pilots[3] = Pilot{X: 20}
	b.Step(Tick)
	assert.Equal(t, 3, s.Additional[0].Carrier)
	assert.Equal(t, 1, s.Pilots[3].Steals)
	assert.Equal(t, 1, s.Additional[0].Streak)
	assert.Equal(t, 7, s.Streak)
	assert.Equal(t, Score{Ticks: 23, Best: 16}, s.Scores[0])
	assert.Equal(t, Score{Ticks: 1, Best: 1}, s.Scores[1])
	assert.Equal(t, best, b.BestTrail(0))
	assert.Equal(t, []Point{s.Additional[0].Hook}, b.BestTrail(1))
}

func TestEachFlagHasItsOwnGustAndSharedSuppliesRotate(t *testing.T) {
	b := twoRings(t)
	s := &b.state
	b.placeSupplies()
	assert.Empty(t, s.Shields)
	assert.Nil(t, s.Volley)
	s.Pilots[0], s.Pilots[1] = Pilot{X: -20}, Pilot{X: 20}
	b.Step(Tick)
	b.nextDrop[0], b.nextDrop[1] = b.ticks+1, b.ticks+2
	b.Step(Tick)
	require.NotNil(t, s.Gust)
	require.Nil(t, s.Additional[0].Gust)
	b.Step(Tick)
	require.NotNil(t, s.Additional[0].Gust)
	assert.Less(t, s.Gust.X, s.Additional[0].Gust.X)
	s.Pilots[3] = Pilot{X: s.Additional[0].Gust.X, Y: s.Additional[0].Gust.Y}
	b.Step(Tick)
	require.NotNil(t, s.Gust)
	assert.Nil(t, s.Additional[0].Gust)
	assert.Equal(t, uint32(1), s.Pilots[3].GustCharges)
	for i, sign := range []float64{-1, 1, -1} {
		b.placeSupplies()
		require.NotEmpty(t, s.Shields)
		for _, drop := range s.Shields {
			assert.Positive(t, sign*drop.X)
		}
		if i == 1 {
			require.NotNil(t, s.Volley)
			assert.Positive(t, s.Volley.X)
		} else {
			assert.Nil(t, s.Volley)
		}
	}
}

func TestNewGustAvoidsTheOtherFlagsGustAndSharedVolley(t *testing.T) {
	first := twoRings(t)
	want := first.placeGust(&Pilot{})
	require.NotNil(t, want)
	for _, shared := range []bool{false, true} {
		b := twoRings(t)
		if shared {
			b.state.Volley = want
		} else {
			b.flags[1].Gust = want
		}
		next := b.placeGust(&Pilot{})
		require.NotNil(t, next)
		assert.GreaterOrEqual(t, distance2(*next, *want), 36.0)
	}
}

func TestANeutralRingCannotRecruitTheCarrierOfALaterFlag(t *testing.T) {
	b := twoRings(t)
	s := &b.state
	s.Pilots[1] = Pilot{X: 20}
	b.Step(Tick)
	require.Equal(t, 1, s.Additional[0].Carrier)
	s.Pilots[1].X = -20
	b.Step(Tick)
	assert.Equal(t, -1, s.Carrier)
	assert.Equal(t, 1, s.Additional[0].Carrier)
}

func TestOverlappingCarriersAreImmuneAndCanNeverClaimEachOthersFlags(t *testing.T) {
	b := twoRings(t)
	s := &b.state
	s.Pilots[0], s.Pilots[3] = Pilot{}, Pilot{}
	s.Carrier, s.Additional[0].Carrier = 0, 3
	b.Step(2 * Tick)
	assert.Equal(t, 0, s.Carrier)
	assert.Equal(t, 3, s.Additional[0].Carrier)
	for _, i := range []int{0, 3} {
		assert.Zero(t, s.Pilots[i].SpinUntil)
		assert.False(t, s.Pilots[i].Boosted)
		assert.False(t, b.rival(6, i))
	}
	s.Shots = []Shot{{X: -41 * Tick, Owner: 6, Until: b.Time() + 0.3}}
	b.Step(Tick)
	require.Len(t, s.Shots, 1)
	s.Shots = nil
	s.Pilots[6] = Pilot{}
	b.Step(Tick)
	assert.Equal(t, 6, s.Carrier)
	assert.Equal(t, 3, s.Additional[0].Carrier)
	assert.Equal(t, 1, s.Pilots[6].Steals)
}

func TestTheSecondRibbonBoostsFollowersAndEachKnockoutOnlyScoresOnce(t *testing.T) {
	b := twoRings(t)
	s := &b.state
	s.Pilots[0], s.Pilots[1] = Pilot{X: -20}, Pilot{X: 20}
	b.Step(Tick)
	s.Pilots[2] = Pilot{X: 20.25}
	b.Step(Tick)
	require.True(t, s.Pilots[2].Boosted)
	s.Pilots[2], s.Pilots[3] = Pilot{}, Pilot{Y: 1}
	b.Step(Tick)
	assert.True(t, b.before(s.Pilots[3].SpinUntil))
	assert.Equal(t, 1, s.Pilots[2].Interceptions)
	assert.Equal(t, 1, s.Scores[0].Interceptions)
	assert.Zero(t, s.Scores[1].Interceptions)
}

func TestOnlyJoinCopiesAllTrailsAndEverySnapshotOwnsItsGusts(t *testing.T) {
	b := twoRings(t)
	cells := b.Cells()
	require.NotEmpty(t, cells)
	cells[0] = -1
	assert.NotEqual(t, cells[0], b.Cells()[0])
	s := &b.state
	s.Pilots[0], s.Pilots[3] = Pilot{X: -20}, Pilot{X: 20}
	b.Step(12 * Tick)
	s.Additional[0].Gust = &Point{Y: 16}
	tick, start := b.State(), b.StartState()
	assert.Nil(t, tick.Trail)
	assert.Nil(t, tick.Additional[0].Trail)
	require.Len(t, start.Trail, tick.TrailCount)
	require.Len(t, start.Additional[0].Trail, tick.Additional[0].TrailCount)
	start.Trail[0].X = 0
	start.Additional[0].Trail[0].X = 0
	start.Additional[0].Carrier = 6
	tick.Additional[0].Gust.Y = 5
	assert.Equal(t, Point{X: -20}, s.Trail[0])
	assert.Equal(t, Point{X: 20}, s.Additional[0].Trail[0])
	assert.Equal(t, 3, s.Additional[0].Carrier)
	assert.Equal(t, &Point{Y: 16}, s.Additional[0].Gust)
}
