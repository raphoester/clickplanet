package flags

import (
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

func arena(t testing.TB, tiles float64) *planes.Ground {
	t.Helper()
	world := []planes.WorldTile{{Point: planes.Vec3{Z: 1}, Inside: true}}
	g, err := planes.NewGround(world, 0.001, 1, tiles)
	require.NoError(t, err)
	return g
}

// An unobstructed eastbound run. Pilot zero enters reach on tick six.
func straight(t testing.TB, teams ...int) *Battle {
	t.Helper()
	b := NewBattle(arena(t, 4800), teams, DefaultRules(), 7)
	b.state.Hook = Point{}
	b.state.Pilots[0] = Pilot{X: -3.5}
	for i := 1; i < len(teams); i++ {
		b.state.Pilots[i] = Pilot{Y: 6 + 3*float64(i)}
	}
	return b
}

func TestTheHookWaitsForReachThenTrailsThePilotThroughATurn(t *testing.T) {
	b := straight(t, 0, 1)
	b.Step(5 * Tick)
	s := b.State()
	assert.Equal(t, -1, s.Carrier)
	assert.Equal(t, Point{}, s.Hook)
	assert.Empty(t, b.StartState().Trail)
	assert.InDelta(t, 0.95, s.HalfWidth, 1e-12)
	assert.Equal(t, []Score{{}, {}}, s.Scores)

	b.Step(Tick)
	s = b.State()
	assert.Equal(t, 0, s.Carrier)
	assert.Zero(t, s.Pilots[0].Steals)
	assert.Equal(t, 1, s.Streak)
	assert.Equal(t, Score{Ticks: 1, Best: 1}, s.Scores[0])
	assert.InDelta(t, 1.7, s.SafeUntil, 1e-12)
	assert.InDelta(t, -1.4, s.Pilots[0].X, 1e-12)
	assert.InDelta(t, -2.95, s.Hook.X, 1e-12)
	assert.Equal(t, []Point{s.Hook}, b.StartState().Trail)

	b.Command(0, Command{Want: math.Pi / 2})
	b.Step(4 * Tick)
	s = b.State()
	assert.InDelta(t, 4*6.5*Tick, s.Pilots[0].Heading, 1e-12)
	assert.Positive(t, s.Pilots[0].Y)
	assert.InDelta(t, -1.55, s.Hook.X, 1e-12)
	assert.InDelta(t, 0, s.Hook.Y, 1e-12)
	b.Step(Tick)
	s = b.State()
	assert.InDelta(t, -1.4+0.2*math.Cos(6.5*Tick), s.Hook.X, 1e-12)
	assert.InDelta(t, 0.2*math.Sin(6.5*Tick), s.Hook.Y, 1e-12)
}

func TestSteeringTakesTheShortWayAcrossPi(t *testing.T) {
	b := straight(t, 0, 1)
	b.state.Pilots[0].Heading = math.Pi - 0.05
	b.Command(0, Command{Want: 3*math.Pi + 0.05})
	b.Step(Tick)
	p := b.State().Pilots[0]
	assert.InDelta(t, -math.Pi+0.05, p.Want, 1e-12)
	assert.InDelta(t, p.Want, p.Heading, 1e-12)
	assert.InDelta(t, -3.5-0.35*math.Cos(0.05), p.X, 1e-12)
	assert.InDelta(t, -0.35*math.Sin(0.05), p.Y, 1e-12)
}

func TestAnEnemyStealsAtGraceExpiryAndOnlyTheNewCarrierScoresThatTick(t *testing.T) {
	b := straight(t, 0, 1)
	b.Step(49 * Tick)
	s := b.State()
	// Slip into the wake one tick before grace expires.
	b.state.Pilots[1] = Pilot{X: s.Hook.X - 2.7}
	b.flights[1] = flight{}
	for range 20 {
		b.flights[1].advance(&b.state.Pilots[1], substep, 0)
	}
	b.Step(Tick)
	s = b.State()
	require.Equal(t, 0, s.Carrier)
	require.True(t, s.Pilots[1].Boosted)
	assert.InDelta(t, 0.7, s.Hook.X-s.Pilots[1].X, 1e-12)
	assert.Equal(t, 45, s.Streak)
	require.Greater(t, len(b.StartState().Trail), 1)
	first := b.StartState().Trail

	b.Step(Tick)
	assert.Equal(t, first, b.BestTrail(0))
	assert.Equal(t, b.StartState().Trail, b.BestTrail(1))
	assert.InDelta(t, s.SafeUntil, b.Time(), 1e-12)
	s = b.State()
	assert.Equal(t, 1, s.Carrier)
	assert.Equal(t, 1, s.Pilots[1].Steals)
	assert.False(t, s.Pilots[1].Boosted)
	assert.InDelta(t, 1.55, s.Pilots[1].X-s.Hook.X, 1e-12)
	assert.InDelta(t, b.Time()+1.5, s.SafeUntil, 1e-12)
	assert.Equal(t, []Score{{Ticks: 45, Best: 45}, {Ticks: 1, Best: 1}}, s.Scores)
	assert.Equal(t, 1, s.Streak)
	assert.Equal(t, 1, s.TrailCount)
	assert.Equal(t, []Point{s.Hook}, b.StartState().Trail)
}

func TestAnAllyCannotTakeTheHookAndAnEnemyMustReachTheHookItself(t *testing.T) {
	b := straight(t, 0, 0, 1)
	b.Step(51 * Tick)
	b.state.Pilots[1] = Pilot{X: b.state.Hook.X - 1}
	b.state.Pilots[2] = Pilot{X: b.state.Pilots[0].X}
	b.Step(Tick)
	s := b.State()
	assert.Equal(t, 0, s.Carrier)
	assert.Equal(t, 47, s.Streak)
	assert.True(t, s.Pilots[1].Boosted)
	assert.False(t, s.Pilots[2].Boosted)
}

func TestSnapshotsAndTheRosterAreIndependentCopies(t *testing.T) {
	teams := []int{0, 1}
	b := straight(t, teams...)
	teams[0] = 1
	b.Step(12 * Tick)
	before, trail := b.State(), b.StartState().Trail
	edit := b.State()
	edit.Pilots[0].X = 0
	edit.Scores[0].Ticks = 0
	b.StartState().Trail[0] = Point{}
	assert.Equal(t, before, b.State())
	assert.Equal(t, trail, b.StartState().Trail)
	b.Step(Tick)
	assert.Equal(t, Score{Ticks: 7, Best: 7}, before.Scores[0])
	assert.Equal(t, Score{Ticks: 8, Best: 8}, b.State().Scores[0])
	assert.Equal(t, before.Hook, trail[len(trail)-1])
}

func TestOneHookPerTickRebuildsTheWholeRoundEvenWhenTheCarrierCrossesItsRibbon(t *testing.T) {
	b := straight(t, 0, 1)
	b.rules.Grace = b.Rules().RoundSeconds
	var client []Point
	for tick := 1; tick <= 3600; tick++ {
		if tick > 6 {
			b.Command(0, Command{Want: float64(tick-6) * 0.15})
		}
		before := b.state.Pilots[0]
		b.Step(Tick)
		s := b.State()
		if s.Carrier < 0 {
			continue
		}
		p := s.Pilots[s.Carrier]
		require.False(t, p.Boosted)
		require.InDelta(t, 0.35, math.Hypot(p.X-before.X, p.Y-before.Y), 1e-12)
		streak := tick - 5
		require.Equal(t, streak, s.Streak)
		require.Equal(t, min(streak, 6+int(math.Floor(float64(streak)*0.36))), s.TrailCount)
		require.InDelta(t, 0.95+0.65*(1-math.Exp(-float64(streak)/450)), s.HalfWidth, 1e-12)
		client = append(client, s.Hook)
		client = client[len(client)-s.TrailCount:]
		if tick == 1800 {
			require.Equal(t, client, b.StartState().Trail)
			client = b.StartState().Trail // rejoin
		}
	}
	assert.InDelta(t, 120, b.Time(), 1e-12)
	assert.Equal(t, Score{Ticks: 3595, Best: 3595}, b.State().Scores[0])
	assert.Len(t, client, 1300)
	assert.Equal(t, client, b.StartState().Trail)
	assert.Equal(t, client, b.BestTrail(0))
}

func TestTheSeedBreaksSimultaneousClaimsAndScoreTies(t *testing.T) {
	g := arena(t, 800)
	teams := []int{0, 1, 2, 3}
	winners, firsts := [4]int{}, [4]int{}
	for seed := range uint64(48) {
		b := NewBattle(g, teams, DefaultRules(), seed)
		b.Step(1)
		require.GreaterOrEqual(t, b.state.Carrier, 0)
		winners[b.state.Carrier]++
		order := Rank(make([]Score, 4), seed)
		require.ElementsMatch(t, teams, order)
		require.Equal(t, order, Rank(make([]Score, 4), seed))
		firsts[order[0]]++
	}
	assert.Positive(t, slices.Min(winners[:]))
	assert.Positive(t, slices.Min(firsts[:]))
}

func TestRankUsesTicksThenBestThenInterceptions(t *testing.T) {
	scores := []Score{
		{Ticks: 40, Best: 40, Interceptions: 99},
		{Ticks: 50, Best: 20, Interceptions: 1},
		{Ticks: 50, Best: 19, Interceptions: 2},
		{Ticks: 50, Best: 20, Interceptions: 3},
	}
	assert.Equal(t, []int{3, 1, 2, 0}, Rank(scores, 7))
}

func TestTheClosestPilotWinsOutsideATie(t *testing.T) {
	b := straight(t, 0, 1, 2)
	b.state.Pilots[0].X = -1.4
	b.state.Pilots[1] = Pilot{X: -0.4}
	b.state.Pilots[2] = Pilot{X: 0.1}
	b.Step(Tick)
	assert.Equal(t, 1, b.State().Carrier)
}
