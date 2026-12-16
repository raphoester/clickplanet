package listen_for_events_handler_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loopmatches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type room records.Kind

func (r room) State(minigame.AccountID) live.Practice {
	return live.Practice{Kind: records.Kind(r), Open: true}
}

type stream struct{ events []*minigamesv1.MinigameEvent }

func (s *stream) Send(event *minigamesv1.MinigameEvent) error {
	s.events = append(s.events, event)
	return nil
}

type reconnect struct{ start live.FlagStarted }

func (r reconnect) Current(minigame.AccountID) (live.FlagStarted, bool) { return r.start, true }

func (r reconnect) Listen(minigame.AccountID) (<-chan live.Event, func()) {
	events := make(chan live.Event, 5)
	events <- live.FlagStarted{Match: r.start.Match, Time: -2.2}
	events <- live.FlagTick{Match: r.start.Match, Time: r.start.Time - flags.Tick}
	events <- live.FlagTick{Match: r.start.Match, Time: r.start.Time}
	events <- live.FlagTick{Match: r.start.Match, Time: r.start.Time + flags.Tick, State: flags.State{
		Objective: flags.Objective{Hook: flags.Point{X: 3}, TrailCount: 3},
	}}
	events <- live.MatchOver{Match: r.start.Match}
	close(events)
	return events, func() {}
}

func TestRejoiningAFlagMatchSkipsTheHooksAlreadyInTheOpeningTrail(t *testing.T) {
	r := reconnect{start: live.FlagStarted{
		Match: minigame.NewMatchID(), Pilot: 1, Time: 5, Heard: 22,
		State: flags.State{Objective: flags.Objective{Hook: flags.Point{X: 2}, TrailCount: 2, Trail: []flags.Point{{X: 1}, {X: 2}}}},
	}}
	h := listen_for_events_handler.New(r, listen_for_events_handler.Rooms{
		Planes: room(records.Planes), Loops: room(records.Loops), Flags: room(records.Flags),
	}, planematches.New(nil, nil, planes.DefaultRules(), cptime.SystemClock{}),
		loopmatches.New(nil, nil, loops.DefaultRules(), cptime.SystemClock{}), r, time.Minute)
	out := &stream{}

	require.NoError(t, h.Listen(t.Context(), minigame.AccountID{15: 1}, out))

	require.Len(t, out.events, 7)
	assert.NotNil(t, out.events[0].GetHeartbeat())
	assert.Equal(t, minigamesv1.Game_GAME_PLANE, out.events[1].GetPractice().GetGame())
	assert.Equal(t, minigamesv1.Game_GAME_LOOP, out.events[2].GetPractice().GetGame())
	assert.Equal(t, minigamesv1.Game_GAME_FLAG, out.events[3].GetPractice().GetGame())
	start := out.events[4].GetFlagMatch()
	require.NotNil(t, start)
	assert.Equal(t, r.start.Match.String(), start.GetMatchId())
	assert.Equal(t, uint32(22), start.GetHeard())
	assert.Len(t, start.GetTrail(), 2)
	tick := out.events[5].GetFlagTick()
	require.NotNil(t, tick)
	assert.InDelta(t, 5+flags.Tick, tick.GetTime(), 1e-9)
	assert.InDelta(t, 3, tick.GetState().GetHook().GetX(), 1e-9)
	assert.NotNil(t, out.events[6].GetMatchOver())
}
