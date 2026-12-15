package flagmatches

import (
	"context"
	"math"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type island struct{}

func (island) Ground(context.Context, minigame.Province) ([]planes.WorldTile, float64, error) {
	return []planes.WorldTile{{Point: planes.Vec3{Z: 1}, Inside: true}}, 0.001, nil
}

var (
	ada = minigame.AccountID{15: 1}
	bob = minigame.AccountID{15: 2}
	cy  = minigame.AccountID{15: 3}
	eve = minigame.AccountID{15: 4}
)

func setupOf() minigame.Setup {
	return minigame.Setup{
		Match: minigame.NewMatchID(), Province: minigame.Province{Board: "earth-2", ID: 173}, Seed: 7,
		Teams: []minigame.Team{
			{Country: "fr", Players: []minigame.AccountID{ada, cy}},
			{Country: "de", Players: []minigame.AccountID{bob}},
		},
	}
}

func TestAFlagMatchCountsOnlyPositiveTicksAndAcknowledgesEachPilotSeparately(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := live.NewHub()
		rules := flags.DefaultRules()
		rules.RoundSeconds = 3 * flags.Tick
		m := New(island{}, hub, rules, cptime.SystemClock{})
		setup := setupOf()
		events, stop := hub.Listen(cy)
		defer stop()
		ended := make(chan minigame.Ranking, 1)
		go func() {
			ranking, err := m.Play(t.Context(), setup)
			assert.NoError(t, err)
			ended <- ranking
		}()

		started, ok := (<-events).(live.FlagStarted)
		require.True(t, ok)
		assert.Equal(t, setup.Match, started.Match)
		assert.Equal(t, setup.Province, started.Province)
		assert.NotEmpty(t, started.Cells)
		assert.Equal(t, []minigame.Country{"fr", "de"}, started.Teams)
		assert.Equal(t, []live.Pilot{{Account: ada, Team: 0}, {Account: cy, Team: 0}, {Account: bob, Team: 1}}, started.Pilots)
		assert.Equal(t, 1, started.Pilot)
		assert.InDelta(t, -IntroSeconds, started.Time, 1e-9)
		assert.Equal(t, -1, started.State.Carrier)
		require.Len(t, started.State.Pilots, 3)
		require.Len(t, started.State.Scores, 2)
		initial := slices.Clone(started.State.Pilots)

		require.NoError(t, m.Send(setup.Match, cy, []flags.Command{{Seq: 5, Want: 1}, {Seq: 5, Want: 2}, {Seq: 4}, {Seq: 6, Want: 0.5}}))
		require.NoError(t, m.Send(setup.Match, ada, []flags.Command{{Seq: 9, Want: 1}}))
		require.ErrorIs(t, m.Send(setup.Match, eve, nil), ErrNotInMatch)
		require.ErrorIs(t, m.Send(minigame.NewMatchID(), cy, nil), ErrNotInMatch)
		_, err := m.Watch(setup.Match, ada)
		require.ErrorIs(t, err, ErrOwnMatch)

		for i := -65; i <= 0; i++ {
			tick, ok := (<-events).(live.FlagTick)
			require.True(t, ok)
			assert.InDelta(t, float64(i)*flags.Tick, tick.Time, 1e-9)
			assert.Zero(t, tick.Ack)
			assert.Equal(t, started.State, tick.State)
		}
		first, ok := (<-events).(live.FlagTick)
		require.True(t, ok)
		assert.Equal(t, uint32(5), first.Ack)
		assert.InDelta(t, flags.Tick, first.Time, 1e-9)
		rejoined, ok := m.Current(cy)
		require.True(t, ok)
		assert.Equal(t, uint32(6), rejoined.Heard)
		assert.Equal(t, first.State, rejoined.State)
		assert.Len(t, rejoined.Trail, first.State.TrailCount)
		watching, err := m.Watch(setup.Match, eve)
		require.NoError(t, err)
		assert.True(t, watching.Watching)
		assert.Zero(t, watching.Heard)
		assert.Equal(t, rejoined.State, watching.State)
		assert.Equal(t, rejoined.Trail, watching.Trail)

		for i := 2; i <= 3; i++ {
			tick, ok := (<-events).(live.FlagTick)
			require.True(t, ok)
			assert.Equal(t, uint32(6), tick.Ack)
			assert.InDelta(t, float64(i)*flags.Tick, tick.Time, 1e-9)
		}
		over, ok := (<-events).(live.MatchOver)
		require.True(t, ok)
		assert.Equal(t, <-ended, over.Ranking)
		assert.Len(t, over.Ranking, 2)
		assert.Equal(t, initial, started.State.Pilots)
		assert.False(t, m.Playing(cy))
		_, err = m.Watch(setup.Match, eve)
		require.ErrorIs(t, err, ErrNoSuchMatch)
	})
}

func TestCallingOffAFlagMatchFreesItsPilotsAndEndsTheWatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := live.NewHub()
		m := New(island{}, hub, flags.DefaultRules(), cptime.SystemClock{})
		setup := setupOf()
		events, stop := hub.Listen(ada)
		defer stop()
		ctx, cancel := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		go func() {
			_, err := m.Play(ctx, setup)
			ended <- err
		}()
		<-events
		watching, err := hub.Watch(setup.Match, live.Watcher{Account: eve}, live.Caps{PerMatch: 1, Total: 1, PerScope: 1, PerAccount: 1})
		require.NoError(t, err)
		defer watching.Stop()
		_, err = m.Play(ctx, setup)
		require.ErrorIs(t, err, ErrAlreadyPlaying)
		_, err = m.Play(ctx, setupOf())
		require.ErrorIs(t, err, ErrInMatch)
		cancel()
		require.ErrorIs(t, <-ended, context.Canceled)
		assert.Equal(t, live.MatchCalledOff{Match: setup.Match}, <-events)
		assert.Equal(t, live.MatchCalledOff{Match: setup.Match}, (<-watching.Frames).Event)
		_, open := <-watching.Frames
		assert.False(t, open)
		assert.False(t, m.Playing(ada))
	})
}

func TestFlagInputsAreFiniteAndBounded(t *testing.T) {
	m := New(island{}, live.NewHub(), flags.DefaultRules(), cptime.SystemClock{})
	id := minigame.NewMatchID()
	for _, want := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		require.ErrorIs(t, m.Send(id, ada, []flags.Command{{Seq: 1, Want: want}}), ErrBadCommand)
	}
	require.ErrorIs(t, m.Send(id, ada, make([]flags.Command, MaxCommands+1)), ErrTooManyInOne)
	var in input
	for seq := range uint32(maxQueued + 5) {
		in.receive([]flags.Command{{Seq: seq}})
	}
	require.Len(t, in.queue, maxQueued)
	assert.Equal(t, uint32(5), in.queue[0].Seq)
}

func TestFlagStandingsKeepTicksBestAndInterceptionsInRankOrder(t *testing.T) {
	mt := match{teams: []minigame.Country{"fr", "de", "it", "es"}, seed: 7}
	scores := []flags.Score{
		{Ticks: 45, Best: 15, Interceptions: 2},
		{Ticks: 45, Best: 16, Interceptions: 1},
		{Ticks: 45, Best: 15, Interceptions: 3},
		{Ticks: 46, Best: 12, Interceptions: 0},
	}
	assert.Equal(t, minigame.Ranking{
		{Country: "es", Tiles: 46, Kills: 12, Deaths: 0},
		{Country: "de", Tiles: 45, Kills: 16, Deaths: 1},
		{Country: "it", Tiles: 45, Kills: 15, Deaths: 3},
		{Country: "fr", Tiles: 45, Kills: 15, Deaths: 2},
	}, mt.ranking(scores))
}
