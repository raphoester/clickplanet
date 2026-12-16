package flags

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheOrangeBonusLastsFiveSecondsEvenInADuel(t *testing.T) {
	duel := straight(t, 0, 1)
	duel.Step(12 * Tick)
	duel.offerFire = true
	duel.placeSupplies()
	require.NotNil(t, duel.state.Volley)
	require.Empty(t, duel.state.Shields)

	b := straight(t, 0, 0, 1, 1, 2, 2)
	b.Step(12 * Tick)
	b.placeSupplies()
	require.Nil(t, b.state.Volley)
	b.placeSupplies()
	s := &b.state
	require.NotNil(t, s.Volley)
	require.Len(t, s.Shields, 1)
	saved := b.State()
	saved.Volley.Y = -500
	assert.NotEqual(t, saved.Volley, s.Volley)
	s.Pilots[1] = Pilot{X: s.Volley.X, Y: s.Volley.Y}
	b.updateSupplies()
	require.Nil(t, s.Volley)
	assert.Zero(t, s.Pilots[1].FireUntil)
	assert.Equal(t, uint32(1), s.Pilots[1].FireCharges)
	b.Command(1, Command{Activate: FirePickup})
	assert.InDelta(t, b.Time()+5, s.Pilots[1].FireUntil, 1e-12)
	assert.Zero(t, s.Pilots[1].FireCharges)
	s.Pilots[1] = Pilot{X: -4, FireUntil: s.Pilots[1].FireUntil}
	s.Pilots[2] = Pilot{X: 4}
	b.ticks += 149
	b.launchShots()
	require.Len(t, s.Shots, 1)
	s.Shots = nil
	b.ready[1] = 0
	b.ticks++
	b.launchShots()
	assert.Empty(t, s.Shots)
}

func TestAutoFireIgnoresAlliesAndTheCarrierAndCreditsAnEscort(t *testing.T) {
	b := straight(t, 0, 0, 0, 1)
	b.Step(12 * Tick)
	s := &b.state
	s.Pilots[0] = Pilot{X: 4}
	s.Pilots[1] = Pilot{FireUntil: 5}
	s.Pilots[2] = Pilot{X: 3}
	s.Pilots[3] = Pilot{X: -5}
	b.launchShots()
	require.Empty(t, s.Shots)
	s.Pilots[3].X = 8
	b.launchShots()
	require.Len(t, s.Shots, 1)
	before := b.State()
	b.launchShots()
	require.Len(t, s.Shots, 1)
	for range 6 {
		b.ticks++
		b.advanceShots()
	}
	require.Empty(t, s.Shots)
	for _, p := range s.Pilots[:3] {
		assert.Zero(t, p.SpinUntil)
	}
	assert.Greater(t, s.Pilots[3].SpinUntil, b.Time())
	assert.Equal(t, 1, s.Pilots[1].Interceptions)
	assert.Equal(t, 1, s.Scores[0].Interceptions)
	assert.InDelta(t, 1.2, before.Shots[0].X, 1e-12)
}

func TestShotsCheckTheCurrentCarrierAndShieldOnImpact(t *testing.T) {
	b := straight(t, 0, 1, 2)
	b.Step(12 * Tick)
	s := &b.state
	s.Pilots[1] = Pilot{FireUntil: 5}
	s.Pilots[2] = Pilot{X: 3, ShieldUntil: 5}
	b.launchShots()
	b.advanceShots()
	assert.Empty(t, s.Shots)
	assert.Zero(t, s.Pilots[2].ShieldUntil)
	assert.Zero(t, s.Pilots[2].SpinUntil)
	b.ticks += 12
	b.launchShots()
	require.Len(t, s.Shots, 1)
	s.Carrier = 2
	b.advanceShots()
	assert.Zero(t, s.Pilots[2].SpinUntil)
	assert.Len(t, s.Shots, 1)
	b.ticks += 10
	b.advanceShots()
	assert.Empty(t, s.Shots)
}

func TestTakingTheFlagPreservesAutoFireAndLiveShots(t *testing.T) {
	b := straight(t, 0, 1, 2)
	b.Step(52 * Tick)
	s := &b.state
	s.Pilots[1] = Pilot{X: s.Hook.X, FireUntil: 10}
	s.Shots = []Shot{{Owner: 1, Heading: math.Pi, Until: b.Time() + 0.3}}
	b.Step(Tick)
	assert.Equal(t, 1, s.Carrier)
	assert.InDelta(t, 10, s.Pilots[1].FireUntil, 1e-12)
	assert.NotEmpty(t, s.Shots)
}

func TestCarrierCanCollectFireThroughAShieldAndFireAtAnOpponent(t *testing.T) {
	b := straight(t, 0, 1)
	b.Step(12 * Tick)
	s := &b.state
	s.Pilots[0] = Pilot{ShieldUntil: 5, GustUntil: 1}
	s.Pilots[1] = Pilot{X: 3}
	s.Volley = &Point{}
	b.updateSupplies()
	require.Nil(t, s.Volley)
	assert.Equal(t, FirePickup, s.Pilots[0].PickupKind)
	assert.Equal(t, b.ticks, s.Pilots[0].PickupTick)
	assert.True(t, b.before(s.Pilots[0].ShieldUntil))
	assert.True(t, b.before(s.Pilots[0].GustUntil))
	b.launchShots()
	require.Empty(t, s.Shots)
	b.Command(0, Command{Activate: FirePickup})
	b.launchShots()
	require.Len(t, s.Shots, 1)
	b.advanceShots()
	assert.True(t, b.before(s.Pilots[1].SpinUntil))
}
