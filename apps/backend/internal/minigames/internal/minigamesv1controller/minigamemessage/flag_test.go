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
		Carrier: 0, Hook: flags.Point{X: 2.125, Y: 4}, SafeUntil: 6.75, Streak: 10,
		Scores: []flags.Score{{Ticks: 45, Best: 15, Interceptions: 2}}, HalfWidth: 0.125, TrailCount: 2,
	}
	started := Event(live.FlagStarted{
		State: state, Trail: []flags.Point{{X: 1, Y: 2}, state.Hook}, Rules: flags.DefaultRules(), Pilot: 1, Heard: 35,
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
		Scores: []*minigamesv1.FlagScore{{Ticks: 45, Best: 15, Interceptions: 2}}, HalfWidth: 0.125, TrailCount: 2,
	}
	assert.True(t, proto.Equal(want, tick.GetState()))
	before := Event(live.FlagTick{State: flags.State{Carrier: -1}}).GetFlagTick()
	assert.Equal(t, int32(-1), before.GetState().GetCarrier())
}
