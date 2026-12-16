package flags

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFullInventoryLeavesTheDropForTheNextPilot(t *testing.T) {
	b := straight(t, 0, 1)
	b.Step(12 * Tick)
	s := &b.state
	p, q := &s.Pilots[0], &s.Pilots[1]
	at := p.point()
	assert.False(t, b.collect(at, NoPickup))
	for range 2 {
		require.True(t, b.collect(at, GustPickup))
	}
	for range 5 {
		require.True(t, b.collect(at, ShieldPickup))
	}
	for range 3 {
		require.True(t, b.collect(at, FirePickup))
	}
	s.Gust, s.Volley, s.Shields = &at, &at, []Point{at}
	b.nextDrop[0] = b.ticks + 20
	b.ticks++
	b.updateGust(0)
	b.updateSupplies()
	assert.NotNil(t, s.Gust)
	assert.NotNil(t, s.Volley)
	assert.Len(t, s.Shields, 1)
	q.X, q.Y = at.X, at.Y+1
	b.updateGust(0)
	b.updateSupplies()
	assert.Nil(t, s.Gust)
	assert.Nil(t, s.Volley)
	assert.Empty(t, s.Shields)
	assert.Equal(t, b.ticks-1, p.PickupTick)
	assert.Equal(t, uint32(2), p.GustCharges)
	assert.Equal(t, uint32(5), p.ShieldCharges)
	assert.Equal(t, uint32(3), p.FireCharges)
	assert.Equal(t, uint32(1), q.GustCharges)
	assert.Equal(t, uint32(1), q.ShieldCharges)
	assert.Equal(t, uint32(1), q.FireCharges)
}

func TestActivationsCanOverlapButNeverSpendOnARefreshOrReplayACollection(t *testing.T) {
	b := straight(t, 0, 1)
	b.Step(12 * Tick)
	p := &b.state.Pilots[0]
	p.GustCharges, p.ShieldCharges, p.FireCharges = 2, 2, 2
	p.PickupTick, p.PickupKind = 8, GustPickup
	b.Command(0, Command{Activate: FirePickup + 1})
	assert.Zero(t, p.FireUntil)
	for _, kind := range []PickupKind{GustPickup, ShieldPickup, FirePickup} {
		b.Command(0, Command{Activate: kind})
	}
	assert.InDelta(t, b.Time()+1.2, p.GustUntil, 1e-12)
	assert.InDelta(t, b.Time()+6, p.ShieldUntil, 1e-12)
	assert.InDelta(t, b.Time()+5, p.FireUntil, 1e-12)
	b.ticks += 35
	for _, kind := range []PickupKind{GustPickup, ShieldPickup, FirePickup} {
		b.Command(0, Command{Activate: kind})
	}
	assert.Equal(t, uint32(1), p.GustCharges)
	assert.Equal(t, uint32(1), p.ShieldCharges)
	assert.Equal(t, uint32(1), p.FireCharges)
	b.ticks++
	b.Command(0, Command{Activate: GustPickup})
	assert.Zero(t, p.GustCharges)
	assert.InDelta(t, b.Time()+1.2, p.GustUntil, 1e-12)
	assert.Equal(t, 8, p.PickupTick)
	assert.Equal(t, GustPickup, p.PickupKind)
}

func TestChargesSurviveAKnockoutAndTransferAndCannotBeUsedWhileSpinningOrAfterTheRound(t *testing.T) {
	b := straight(t, 0, 1)
	b.Step(54 * Tick)
	p := &b.state.Pilots[1]
	b.Command(1, Command{Activate: FirePickup})
	assert.Zero(t, p.FireUntil)
	p.FireCharges, p.ShieldCharges = 1, 2
	b.knock(1, 0, 1)
	b.Command(1, Command{Activate: FirePickup})
	assert.Equal(t, uint32(1), p.FireCharges)
	assert.Zero(t, p.FireUntil)
	b.Step(18 * Tick)
	b.Command(1, Command{Activate: FirePickup})
	assert.Zero(t, p.FireCharges)
	assert.InDelta(t, b.Time()+5, p.FireUntil, 1e-12)
	p.X, p.Y = b.state.Hook.X, b.state.Hook.Y
	b.Step(Tick)
	require.Equal(t, 1, b.state.Carrier)
	assert.Equal(t, uint32(2), p.ShieldCharges)
	b.rules.RoundSeconds = b.Time()
	b.Command(1, Command{Activate: ShieldPickup})
	assert.Equal(t, uint32(2), p.ShieldCharges)
	assert.Zero(t, p.ShieldUntil)
}
