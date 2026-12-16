package flags

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheRibbonBoostsAllyAndEnemyAndHasRoundEnds(t *testing.T) {
	b := straight(t, 0, 0, 1)
	b.Step(24 * Tick)
	p := b.state.Pilots
	h := b.state.Hook.X
	p[1], p[2] = Pilot{X: h - 2.45, Y: 0.9}, Pilot{X: h, Y: -0.9}
	b.Step(Tick)
	require.True(t, p[1].Boosted)
	require.True(t, p[2].Boosted)
	before := b.State()
	b.Step(Tick)
	for i, speed := range []float64{10.5, 14.175, 14.175} {
		assert.InDelta(t, speed*Tick, p[i].X-before.Pilots[i].X, 1e-12)
	}
	for i := 1; i <= 2; i++ {
		p[i].Y = 1.65
	}
	b.Step(Tick)
	assert.False(t, p[1].Boosted)
	assert.False(t, p[2].Boosted)

	s := b.State()
	// Just inside the edge between samples, outside both sample disks.
	inside := b.state.ribbon(Point{s.Hook.X - 0.175, s.HalfWidth - 0.001})
	assert.True(t, inside)
	inside = b.state.ribbon(Point{s.Hook.X + 0.9, s.HalfWidth - 0.1})
	assert.False(t, inside)
}

func TestAnInterceptionPrecedesAStealAndSpinsBothPilotsForEighteenTicks(t *testing.T) {
	b := straight(t, 0, 0, 1)
	b.Step(51 * Tick)
	p := b.state.Pilots
	h := b.state.Hook.X
	p[1], p[2] = Pilot{X: h, Y: 0.2}, Pilot{X: h, Y: -0.2}
	b.Step(Tick)
	s := b.State()
	require.Equal(t, 0, s.Carrier)
	assert.Greater(t, p[1].Y, s.HalfWidth)
	assert.Less(t, p[2].Y, -s.HalfWidth)
	assert.InDelta(t, p[1].Y, -p[2].Y, 1e-12)
	assert.Equal(t, 1, p[1].Interceptions)
	assert.Zero(t, p[2].Interceptions)
	assert.Equal(t, []Score{{Ticks: 47, Best: 47, Interceptions: 1}, {}}, s.Scores)
	for i := 1; i <= 2; i++ {
		assert.InDelta(t, b.Time()+0.6, p[i].SpinUntil, 1e-12)
		assert.False(t, p[i].Boosted)
	}
	b.Step(9 * Tick)
	assert.InDelta(t, math.Pi, math.Abs(p[1].Heading), 1e-12)
	assert.InDelta(t, s.Pilots[1].Y, p[1].Y, 1e-12)
	// A hook passing a stunned chaser does not give a boost or a steal.
	p[2].X, p[2].Y = b.state.Hook.X, 0
	b.Step(Tick)
	assert.Equal(t, 0, b.state.Carrier)
	assert.False(t, p[2].Boosted)
	b.Step(8 * Tick)
	assert.InDelta(t, b.Time(), p[1].SpinUntil, 1e-12)
	assert.InDelta(t, 0, p[1].Heading, 1e-12)
	assert.InDelta(t, s.Pilots[1].X, p[1].X, 1e-12)
	b.Step(Tick)
	assert.Greater(t, p[1].X, s.Pilots[1].X)
}

func TestRivalsCollideOnAndOffTheRibbonButAlliesPassThrough(t *testing.T) {
	for _, test := range []struct {
		name  string
		team  int
		dx, y float64
		spin  bool
	}{
		{"two chasers", 2, 1.64, 0, true},
		{"same country", 1, 0, 0, false},
		{"apart", 2, 1.66, 0, false},
		{"off the ribbon", 2, 0, 1.2, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			b := straight(t, 0, 1, test.team)
			b.Step(24 * Tick)
			p := b.state.Pilots
			h := b.state.Hook.X - 2
			p[1], p[2] = Pilot{X: h - test.dx, Y: test.y}, Pilot{X: h, Y: test.y}
			b.Step(Tick)
			assert.Equal(t, test.spin, p[1].SpinUntil > b.Time())
			assert.Equal(t, test.spin, p[2].SpinUntil > b.Time())
			assert.Zero(t, p[0].SpinUntil)
			for _, score := range b.state.Scores {
				assert.Zero(t, score.Interceptions)
			}
		})
	}
}

func TestAPlanePinnedAgainstAWallCollidesAgainWhenRecoveryEnds(t *testing.T) {
	rules := DefaultRules()
	rules.Speed, rules.Grace = 0, 120
	b := NewBattle(arena(t, 1), []int{0, 1}, rules, 7)
	// On a single tile neither pilot has room to get clear of the other.
	require.Equal(t, 1, b.field.Count())
	b.state.Carrier = 0
	b.state.SafeUntil = 120
	b.Step(54 * Tick)
	require.InDelta(t, Tick+rules.Spin, b.state.Pilots[1].SpinUntil, 1e-12)
	b.Step(Tick)
	require.InDelta(t, Tick+rules.Spin+recovery, b.Time(), 1e-12)
	s := b.State()
	assert.Zero(t, s.Pilots[0].SpinUntil)
	assert.InDelta(t, b.Time()+rules.Spin, s.Pilots[1].SpinUntil, 1e-12)
	for _, p := range s.Pilots {
		assert.True(t, b.land(Point{p.X, p.Y}))
	}
}

func TestOverlappingGhostsCollideOnTheFirstTickBothAreSolid(t *testing.T) {
	for _, test := range []struct {
		name  string
		delay int
	}{
		{"simultaneous", 0},
		{"staggered", 9},
	} {
		t.Run(test.name, func(t *testing.T) {
			b := straight(t, 0, 1)
			b.rules.Speed = 0
			p := b.state.Pilots
			p[0] = Pilot{X: -5, SpinUntil: b.rules.Spin}
			p[1] = Pilot{X: -5, SpinUntil: b.rules.Spin + float64(test.delay)*Tick}
			until := p[1].SpinUntil + recovery
			for range 53 + test.delay {
				b.Step(Tick)
			}
			require.InDelta(t, until-Tick, b.Time(), 1e-12)
			require.InDelta(t, b.rules.Spin, p[0].SpinUntil, 1e-12)
			require.InDelta(t, until-recovery, p[1].SpinUntil, 1e-12)
			b.Step(Tick)
			for _, pilot := range p {
				assert.InDelta(t, until+b.rules.Spin, pilot.SpinUntil, 1e-12)
			}
			assert.Greater(t, distance2(p[0].point(), p[1].point()), collision*collision)
		})
	}
}
