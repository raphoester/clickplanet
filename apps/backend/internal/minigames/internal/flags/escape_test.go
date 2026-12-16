package flags

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpponentsCrashBeforePickupAndGetTimeToRecover(t *testing.T) {
	b := straight(t, 0, 1)
	b.state.Pilots[1] = Pilot{X: -3.5, Y: 1}
	b.Step(Tick)
	s := b.State()
	require.Equal(t, -1, s.Carrier)
	for _, p := range s.Pilots {
		assert.InDelta(t, Tick+0.6, p.SpinUntil, 1e-12)
		assert.Zero(t, p.Interceptions)
	}
	require.Greater(t, s.Pilots[1].Y-s.Pilots[0].Y, collision)
	b.Step(18 * Tick)
	require.InDelta(t, s.Pilots[1].SpinUntil, b.Time(), 1e-12)
	// A second contact after separating has no effect
	// until the entire recovery interval has elapsed.
	b.state.Pilots[1].Y = b.state.Pilots[0].Y
	b.Step(Tick)
	assert.InDelta(t, s.Pilots[0].SpinUntil, b.state.Pilots[0].SpinUntil, 1e-12)
	b.state.Pilots[1].Y = 8
	b.Step(34 * Tick)
	b.state.Pilots[1].Y = b.state.Pilots[0].Y
	b.Step(Tick)
	assert.Greater(t, b.state.Pilots[0].SpinUntil, b.Time())
}

func TestArmourRepelsAHeadOnHitButLeavesTheHookVulnerable(t *testing.T) {
	for _, front := range []bool{false, true} {
		b := straight(t, 0, 1)
		b.Step(54 * Tick)
		s := b.State()
		if front {
			b.state.Pilots[1] = Pilot{X: s.Pilots[0].X + 1.8, Heading: math.Pi, Want: math.Pi}
		} else {
			b.state.Pilots[1] = Pilot{X: s.Hook.X + 0.2}
		}
		b.Step(Tick)
		after := b.State()
		assert.Zero(t, after.Pilots[0].SpinUntil)
		if front {
			assert.Equal(t, 0, after.Carrier)
			assert.Greater(t, after.Pilots[1].SpinUntil, b.Time())
		} else {
			assert.Equal(t, 1, after.Carrier)
			assert.Zero(t, after.Pilots[1].SpinUntil)
		}
	}
}

func TestOnlyTheCarrierCanCollectAReachableLightningDrop(t *testing.T) {
	b := straight(t, 0, 1)
	b.Step(33 * Tick)
	s := b.State()
	require.NotNil(t, s.Gust)
	require.True(t, b.land(*s.Gust))
	d := math.Sqrt(distance2(s.Pilots[0].point(), *s.Gust))
	assert.GreaterOrEqual(t, d, 12.0)
	assert.LessOrEqual(t, d, 16.0)
	point := *s.Gust
	s.Gust.X = -500
	assert.Equal(t, point, *b.state.Gust)
	b.state.Pilots[1] = Pilot{X: point.X, Y: point.Y}
	b.Step(Tick)
	assert.Equal(t, point, *b.state.Gust)
	assert.Zero(t, b.state.GustUntil)

	b.state.Pilots[1] = Pilot{X: -12, Y: 12}
	b.state.Pilots[0] = Pilot{X: point.X, Y: point.Y}
	b.Step(Tick)
	require.Nil(t, b.state.Gust)
	require.InDelta(t, b.Time()+1.2, b.state.GustUntil, 1e-12)
	b.Command(0, Command{Want: math.Pi / 2})
	for tick := range 37 {
		before := b.state.Pilots[0].point()
		b.Step(Tick)
		speed := b.rules.Speed
		if tick < 36 {
			speed *= 1.55
		}
		if tick == 0 {
			assert.InDelta(t, 1.6*5.2*Tick, b.state.Pilots[0].Heading, 1e-12)
		}
		assert.InDelta(t, speed*Tick, math.Sqrt(distance2(before, b.state.Pilots[0].point())), 1e-10)
		assert.False(t, b.state.Pilots[0].Boosted)
	}
	assert.Zero(t, b.state.GustUntil)
}

func TestAMissExpiresAndNeitherDropNorSpeedSurvivesASteal(t *testing.T) {
	b := straight(t, 0, 1)
	b.Step(54 * Tick)
	b.state.Gust = &Point{Y: 10}
	b.nextDrop = b.ticks + 1
	b.Step(Tick)
	assert.Nil(t, b.state.Gust)
	assert.Zero(t, b.state.GustUntil)
	assert.Greater(t, b.nextDrop, b.ticks)
	for _, burst := range []bool{false, true} {
		b := straight(t, 0, 1)
		b.Step(54 * Tick)
		if burst {
			b.state.Gust = nil
			b.state.GustUntil = b.Time() + 1
		} else {
			b.state.Gust = &Point{Y: 10}
		}
		b.state.Pilots[1] = Pilot{X: b.state.Hook.X}
		b.Step(Tick)
		assert.Equal(t, 1, b.state.Carrier)
		assert.Nil(t, b.state.Gust)
		assert.Zero(t, b.state.GustUntil)
	}
}

func TestNoLightningOverTheSea(t *testing.T) {
	b := NewBattle(arena(t, 1), []int{0, 1}, DefaultRules(), 1)
	require.Nil(t, b.placeGust(&b.state.Pilots[0]))
}
