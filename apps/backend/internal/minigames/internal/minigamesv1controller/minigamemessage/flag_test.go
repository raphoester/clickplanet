package minigamemessage

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
)

func TestFlagSnapshotsAndTicksCarryTheSameStateButOnlyTheStartHasTheTrail(t *testing.T) {
	state := flags.State{
		Pilots: []flags.Pilot{{
			X: 1.25, Y: 2, Heading: 3, Want: -1, Boosted: true, SpinUntil: 5.5, Interceptions: 6, Steals: 7,
		}},
		Objective: flags.Objective{
			Carrier: 0, Hook: flags.Point{X: 2.125, Y: 4}, SafeUntil: 6.75, Streak: 10,
			Gust: &flags.Point{X: -3.25, Y: 12}, HalfWidth: 0.125, TrailCount: 2,
			Trail: []flags.Point{{X: 1, Y: 2}, {X: 2.125, Y: 4}},
		},
		Shields: []flags.Point{{X: 2, Y: -5}, {X: 0, Y: 7.25}},
		Scores:  []flags.Score{{Ticks: 45, Best: 15, Interceptions: 2}},
	}
	started := Event(live.FlagStarted{
		State: state, Rules: flags.DefaultRules(), Pilot: 1, Heard: 35,
	}).GetFlagMatch()
	require.NotNil(t, started)
	assert.Equal(t, uint32(1), started.GetPilot())
	assert.Equal(t, uint32(35), started.GetHeard())
	require.Len(t, started.GetTrail(), 2)
	assert.InDelta(t, 1, started.GetTrail()[0].GetX(), 1e-9)
	assert.True(t, proto.Equal(started.GetState().GetHook(), started.GetTrail()[1]))
	assert.InDelta(t, flags.DefaultRules().Reach, started.GetRules().GetReach(), 1e-9)

	tick := Event(live.FlagTick{State: state, Ack: 34, Watchers: 3}).GetFlagTick()
	require.NotNil(t, tick)
	assert.Equal(t, uint32(34), tick.GetAck())
	assert.Equal(t, uint32(3), tick.GetWatchers())
	assert.True(t, proto.Equal(started.GetState(), tick.GetState()))
	want := &minigamesv1.FlagState{
		Pilots: []*minigamesv1.FlagPilot{{
			X: 1.25, Y: 2, Heading: 3, Want: -1, Boosted: true, SpinUntil: 5.5, Interceptions: 6, Steals: 7,
		}},
		Carrier: 0, Hook: &minigamesv1.FlagPoint{X: 2.125, Y: 4}, SafeUntil: 6.75, Streak: 10,
		Gust:    &minigamesv1.FlagPoint{X: -3.25, Y: 12},
		Shields: []*minigamesv1.FlagPoint{{X: 2, Y: -5}, {X: 0, Y: 7.25}},
		Scores:  []*minigamesv1.FlagScore{{Ticks: 45, Best: 15, Interceptions: 2}}, HalfWidth: 0.125, TrailCount: 2,
	}
	assert.True(t, proto.Equal(want, tick.GetState()))
	state.Gust, state.Pilots[0].GustUntil = nil, 8.25
	state.Shields, state.Pilots[0].ShieldUntil = nil, 9.5
	active := Event(live.FlagTick{State: state}).GetFlagTick().GetState()
	assert.Nil(t, active.GetGust())
	assert.InDelta(t, 8.25, active.GetGustUntil(), 1e-9)
	assert.Empty(t, active.GetShields())
	require.Len(t, active.GetPilots(), 1)
	assert.InDelta(t, 9.5, active.GetPilots()[0].GetShieldUntil(), 1e-9)
	rejoined := Event(live.FlagStarted{State: state, Watching: true}).GetFlagMatch()
	assert.True(t, proto.Equal(active, rejoined.GetState()))
	before := Event(live.FlagTick{State: flags.State{Objective: flags.Objective{Carrier: -1}}}).GetFlagTick()
	assert.Equal(t, int32(-1), before.GetState().GetCarrier())
	assert.Nil(t, before.GetState().GetGust())
	assert.Zero(t, before.GetState().GetGustUntil())
}

func TestFlagPickupTimingBelongsToEachPilotAcrossCarrierChanges(t *testing.T) {
	state := flags.State{
		Objective: flags.Objective{Carrier: 1},
		Pilots: []flags.Pilot{
			{GustUntil: 8.5, PickupTick: 180, PickupKind: flags.GustPickup, GustCharges: 2},
			{GustUntil: 7.5, ShieldUntil: 11, PickupTick: 181, PickupKind: flags.ShieldPickup, ShieldCharges: 5},
			{FireUntil: 11.5, PickupTick: 195, PickupKind: flags.FirePickup, FireCharges: 3},
			{},
		},
	}
	snapshot := Event(live.FlagStarted{State: state, Time: 6.5, Watching: true}).GetFlagMatch().GetState()
	require.Len(t, snapshot.GetPilots(), 4)
	assert.InDelta(t, 7.5, snapshot.GetGustUntil(), 1e-9)
	assert.InDelta(t, 8.5, snapshot.GetPilots()[0].GetGustUntil(), 1e-9)
	assert.InDelta(t, 7.5, snapshot.GetPilots()[1].GetGustUntil(), 1e-9)
	kinds := []minigamesv1.FlagPickupKind{
		minigamesv1.FlagPickupKind_FLAG_PICKUP_KIND_GUST, minigamesv1.FlagPickupKind_FLAG_PICKUP_KIND_SHIELD,
		minigamesv1.FlagPickupKind_FLAG_PICKUP_KIND_FIRE, minigamesv1.FlagPickupKind_FLAG_PICKUP_KIND_UNSPECIFIED,
	}
	for i, pilot := range snapshot.GetPilots() {
		assert.Equal(t, kinds[i], pilot.GetPickupKind())
		assert.Equal(t, uint32(state.Pilots[i].PickupTick), pilot.GetPickupTick())
		assert.Equal(t, state.Pilots[i].GustCharges, pilot.GetGustCharges())
		assert.Equal(t, state.Pilots[i].ShieldCharges, pilot.GetShieldCharges())
		assert.Equal(t, state.Pilots[i].FireCharges, pilot.GetFireCharges())
	}
	state.Carrier = 0
	tick := Event(live.FlagTick{State: state, Time: 6.6}).GetFlagTick().GetState()
	assert.InDelta(t, 8.5, tick.GetGustUntil(), 1e-9)
	for i, pilot := range snapshot.GetPilots() {
		assert.True(t, proto.Equal(pilot, tick.GetPilots()[i]))
	}
	state.Carrier = -1
	assert.Zero(t, flagState(state).GetGustUntil())
}

func TestFlagVolleyPickupAndLiveShotsReachSpectators(t *testing.T) {
	state := flags.State{Pilots: make([]flags.Pilot, 2), Volley: &flags.Point{X: 2.5, Y: -4}}
	initial := Event(live.FlagStarted{State: state, Watching: true}).GetFlagMatch().GetState()
	assert.True(t, proto.Equal(&minigamesv1.FlagPoint{X: 2.5, Y: -4}, initial.GetVolley()))
	assert.Empty(t, initial.GetShots())

	state.Volley = nil
	state.Pilots[1].FireUntil = 95
	state.Shots = []flags.Shot{
		{X: 7.5, Y: -4, Heading: -0.5, Owner: 1, Until: 91.25},
		{X: 4.5, Y: -3, Heading: 0.25, Owner: 1, Until: 91.5},
	}
	tick := Event(live.FlagTick{State: state, Time: 91}).GetFlagTick().GetState()
	assert.Nil(t, tick.GetVolley())
	require.Len(t, tick.GetPilots(), 2)
	assert.Zero(t, tick.GetPilots()[0].GetFireUntil())
	assert.InDelta(t, 95, tick.GetPilots()[1].GetFireUntil(), 1e-9)
	require.Len(t, tick.GetShots(), 2)
	assert.True(t, proto.Equal(&minigamesv1.FlagShot{
		X: 7.5, Y: -4, Heading: -0.5, Owner: 1, Until: 91.25,
	}, tick.GetShots()[0]))
	assert.InDelta(t, 91.5, tick.GetShots()[1].GetUntil(), 1e-9)
	rejoined := Event(live.FlagStarted{State: state, Watching: true, Time: 91}).GetFlagMatch()
	assert.True(t, proto.Equal(tick, rejoined.GetState()))
}

func TestAdditionalFlagsKeepTheirOrderAndOnlySendTheirTrailsOnJoin(t *testing.T) {
	state := flags.State{
		Objective: flags.Objective{Carrier: -1},
		Additional: []flags.Objective{
			{
				Carrier: 1, Hook: flags.Point{X: 9}, SafeUntil: 5, Streak: 2, HalfWidth: 1.25, TrailCount: 2,
				Gust: &flags.Point{Y: 3}, Trail: []flags.Point{{X: 8}, {X: 9}},
			},
			{Carrier: -1, Hook: flags.Point{X: -16}},
		},
	}
	joined := Event(live.FlagStarted{State: state, Watching: true}).GetFlagMatch().GetState()
	tick := Event(live.FlagTick{State: state}).GetFlagTick().GetState()
	require.Len(t, joined.GetAdditional(), 2)
	require.Len(t, tick.GetAdditional(), 2)
	want := &minigamesv1.FlagObjective{
		Carrier: 1, Hook: &minigamesv1.FlagPoint{X: 9}, SafeUntil: 5, Streak: 2, HalfWidth: 1.25, TrailCount: 2,
		Gust: &minigamesv1.FlagPoint{Y: 3}, Trail: []*minigamesv1.FlagPoint{{X: 8}, {X: 9}},
	}
	assert.True(t, proto.Equal(want, joined.GetAdditional()[0]))
	want.Trail = nil
	assert.True(t, proto.Equal(want, tick.GetAdditional()[0]))
	assert.Equal(t, int32(-1), tick.GetAdditional()[1].GetCarrier())
	assert.True(t, proto.Equal(joined.GetAdditional()[1], tick.GetAdditional()[1]))
}
