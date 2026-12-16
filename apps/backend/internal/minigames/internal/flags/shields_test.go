package flags

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShieldsOnBothFlanksRemainOnTheGroundAcrossASteal(t *testing.T) {
	b := straight(t, 0, 0, 1, 1, 2, 2)
	b.Step(30 * Tick)
	s := b.State()
	require.Len(t, s.Shields, 2)
	assert.Negative(t, s.Shields[0].Y*s.Shields[1].Y)
	for _, drop := range s.Shields {
		require.True(t, b.land(drop))
		require.True(t, clearOf(drop, b.state.Trail, 6))
		if s.Gust != nil {
			assert.GreaterOrEqual(t, distance2(drop, *s.Gust), 36.0)
		}
	}
	s.Shields[0].X = -999
	require.NotEqual(t, s.Shields[0], b.state.Shields[0])
	b.Step(24 * Tick)
	before := b.State()
	require.NotEmpty(t, before.Shields)
	b.state.Pilots[2] = Pilot{X: before.Hook.X, ShieldUntil: 6}
	b.Step(Tick)
	assert.Equal(t, 2, b.state.Carrier)
	assert.InDelta(t, 6, b.state.Pilots[2].ShieldUntil, 1e-12)
	assert.Equal(t, before.Shields, b.state.Shields)

	small := straight(t, 0, 1)
	small.Step(30 * Tick)
	assert.Len(t, small.state.Shields, 1)
}

func TestTheNearestEligiblePilotCanStockShieldsIncludingTheCarrier(t *testing.T) {
	b := straight(t, 0, 1, 1, 1)
	b.Step(12 * Tick)
	s := &b.state
	s.Shields = []Point{s.Pilots[0].point(), {X: 4, Y: 7}}
	s.Pilots[1] = Pilot{X: 3, Y: 7}
	s.Pilots[2] = Pilot{X: 4, Y: 7}
	s.Pilots[3] = Pilot{X: 4, Y: 7, SpinUntil: 1.5}
	b.updateSupplies()
	require.Empty(t, s.Shields)
	assert.Zero(t, s.Pilots[0].ShieldUntil)
	assert.Equal(t, uint32(1), s.Pilots[0].ShieldCharges)
	assert.Equal(t, ShieldPickup, s.Pilots[0].PickupKind)
	assert.Zero(t, s.Pilots[1].ShieldCharges)
	assert.Equal(t, uint32(1), s.Pilots[2].ShieldCharges)
	assert.Zero(t, s.Pilots[3].ShieldCharges)
	b.Command(2, Command{Activate: ShieldPickup})
	expiry := b.Time() + 6
	assert.InDelta(t, expiry, s.Pilots[2].ShieldUntil, 1e-12)
	b.ticks++
	s.Shields = []Point{{X: 4, Y: 7}}
	b.updateSupplies()
	assert.Empty(t, s.Shields)
	assert.InDelta(t, expiry, s.Pilots[2].ShieldUntil, 1e-12)
	assert.Equal(t, uint32(1), s.Pilots[2].ShieldCharges)
	assert.Zero(t, s.Pilots[1].ShieldCharges)
}

func TestAShieldAbsorbsOneCollisionAndOnlySuccessfulBlocksScore(t *testing.T) {
	for _, test := range []struct {
		name          string
		guard, chaser float64
	}{
		{"defender protected", 5, 0},
		{"thief protected", 0, 5},
		{"both protected", 5, 5},
		{"expires on contact", 13 * Tick, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			b := straight(t, 0, 0, 1)
			b.Step(12 * Tick)
			s := &b.state
			s.Pilots[1] = Pilot{X: -4, Y: 2, ShieldUntil: test.guard}
			s.Pilots[2] = Pilot{X: -4, Y: 3, ShieldUntil: test.chaser}
			b.Step(Tick)
			assert.Equal(t, test.guard <= b.Time(), s.Pilots[1].SpinUntil > b.Time())
			assert.Equal(t, test.chaser <= b.Time(), s.Pilots[2].SpinUntil > b.Time())
			assert.Equal(t, test.chaser <= b.Time(), s.Scores[0].Interceptions == 1)
			assert.False(t, b.before(s.Pilots[1].ShieldUntil))
			assert.False(t, b.before(s.Pilots[2].ShieldUntil))
		})
	}
}

func TestTheShieldCanBreachTheNoseButCannotBeUsedTwice(t *testing.T) {
	b := straight(t, 0, 1)
	b.Step(12 * Tick)
	s := &b.state
	s.Pilots[1] = Pilot{X: s.Pilots[0].X + 1, ShieldUntil: 6}
	b.Step(Tick)
	assert.Zero(t, s.Pilots[1].SpinUntil)
	assert.Zero(t, s.Pilots[1].ShieldUntil)
	b.Step(Tick)
	assert.Zero(t, s.Pilots[1].SpinUntil)
	s.Pilots[1].X += 4
	b.Step(Tick)
	s.Pilots[1].X -= 4
	b.Step(Tick)
	assert.Greater(t, s.Pilots[1].SpinUntil, b.Time())
}

func TestCarrierShieldDeniesOneStealThenReopensTheRing(t *testing.T) {
	b := straight(t, 0, 1)
	b.Step(55 * Tick)
	s := &b.state
	s.Shields = []Point{s.Pilots[0].point()}
	b.updateSupplies()
	b.Command(0, Command{Activate: ShieldPickup})
	s.Pilots[1] = Pilot{X: s.Hook.X}
	oldStreak := s.Streak
	b.Step(Tick)
	assert.Equal(t, 0, s.Carrier)
	assert.Equal(t, oldStreak+1, s.Streak)
	assert.Zero(t, s.Pilots[0].ShieldUntil)
	assert.Zero(t, s.Pilots[1].Steals)
	assert.InDelta(t, b.Time()+shieldGrace, s.SafeUntil, 1e-12)
	b.Step(17 * Tick)
	assert.Equal(t, 0, s.Carrier)
	s.Pilots[1] = Pilot{X: s.Hook.X}
	b.Step(Tick)
	assert.Equal(t, 1, s.Carrier)
	assert.Equal(t, 1, s.Pilots[1].Steals)
}
