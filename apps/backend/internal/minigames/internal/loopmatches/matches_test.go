package loopmatches

import (
	"context"
	"math"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type square struct{}

func (square) Ground(context.Context, minigame.Province) ([]planes.WorldTile, float64, error) {
	const lat, lon, half, gap = 40.4, -82.8, 2.0, 0.08
	stretch := math.Cos(lat * math.Pi / 180)
	var world []planes.WorldTile
	for la := lat - half - gap; la <= lat+half+gap; la += gap {
		for lo := lon - half/stretch - gap; lo <= lon+half/stretch+gap; lo += gap / stretch {
			phi, theta := la*math.Pi/180, lo*math.Pi/180
			world = append(world, planes.WorldTile{
				Point:  planes.Vec3{X: math.Cos(phi) * math.Sin(theta), Y: math.Sin(phi), Z: math.Cos(phi) * math.Cos(theta)},
				Inside: math.Abs(la-lat) <= half && math.Abs(lo-lon) <= half/stretch,
			})
		}
	}
	return world, gap * math.Pi / 180, nil
}

type heard struct {
	mu     sync.Mutex
	events map[minigame.AccountID][]live.Event
}

func (h *heard) Tell(account minigame.AccountID, event live.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events[account] = append(h.events[account], event)
}

func (h *heard) Show(minigame.MatchID, live.Event) {}

func (h *heard) EndWatch(minigame.MatchID) {}

func (h *heard) Watchers(minigame.MatchID) int { return 0 }

func (h *heard) of(account minigame.AccountID) []live.Event {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]live.Event(nil), h.events[account]...)
}

var (
	ada = minigame.AccountID{15: 1}
	bob = minigame.AccountID{15: 2}
	cy  = minigame.AccountID{15: 3}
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

func shortRules() loops.Rules {
	rules := loops.DefaultRules()
	rules.RoundSeconds = 1.5
	return rules
}

func steer(ctx context.Context, m *Matches, setup minigame.Setup, account minigame.AccountID) {
	ticker := time.NewTicker(time.Second / 30)
	defer ticker.Stop()
	seq := uint32(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			seq++
			_ = m.Send(setup.Match, account, []loops.Command{{Seq: seq, Want: float64(seq) / 10}})
		}
	}
}

func TestATeamMatchPlaysToAStrictRankingAndTellsEachTick(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := &heard{events: map[minigame.AccountID][]live.Event{}}
		m := New(square{}, hub, shortRules(), cptime.SystemClock{})
		setup := setupOf()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go steer(ctx, m, setup, ada)
		go steer(ctx, m, setup, bob)

		ranking, err := m.Play(t.Context(), setup)

		require.NoError(t, err)
		require.Len(t, ranking, 2)
		assert.ElementsMatch(t, []minigame.Country{"fr", "de"}, []minigame.Country{ranking[0].Country, ranking[1].Country})
		events := hub.of(cy)
		started, ok := events[0].(live.LoopStarted)
		require.True(t, ok)
		assert.Equal(t, 1, started.Pilot)
		assert.Len(t, started.Homes, 2)
		assert.InDelta(t, -IntroSeconds, started.Time, 1e-9)
		over, ok := events[len(events)-1].(live.MatchOver)
		require.True(t, ok)
		assert.Equal(t, ranking, over.Ranking)
		var acked uint32
		ticks := 0
		for _, event := range hub.of(ada) {
			if tick, ok := event.(live.LoopTick); ok {
				acked = max(acked, tick.Ack)
				ticks++
				assert.Len(t, tick.Pilots, 3)
			}
		}
		assert.Positive(t, acked)
		assert.Greater(t, ticks, 60)
		assert.False(t, m.Playing(ada))
	})
}

func TestACommandThatTurnsToNoNumberIsRefused(t *testing.T) {
	m := New(square{}, &heard{events: map[minigame.AccountID][]live.Event{}}, shortRules(), cptime.SystemClock{})

	err := m.Send(minigame.NewMatchID(), ada, []loops.Command{{Seq: 1, Want: math.NaN()}})

	require.ErrorIs(t, err, ErrBadCommand)
}

func TestACallerOutsideTheMatchCannotSteer(t *testing.T) {
	m := New(square{}, &heard{events: map[minigame.AccountID][]live.Event{}}, shortRules(), cptime.SystemClock{})

	err := m.Send(minigame.NewMatchID(), ada, []loops.Command{{Seq: 1, Want: 1}})

	require.ErrorIs(t, err, ErrNotInMatch)
}

func TestAnInfiniteCommandIsRefusedAndAHugeOneStaysAHeading(t *testing.T) {
	m := New(square{}, &heard{events: map[minigame.AccountID][]live.Event{}}, shortRules(), cptime.SystemClock{})
	for _, want := range []float64{math.Inf(1), math.Inf(-1)} {
		err := m.Send(minigame.NewMatchID(), ada, []loops.Command{{Seq: 1, Want: want}})

		require.ErrorIs(t, err, ErrBadCommand)
	}
	world, spacing, err := square{}.Ground(t.Context(), minigame.Province{})
	require.NoError(t, err)
	ground, err := planes.NewGround(world, spacing, 2, loops.DefaultRules().TilesPerPlayer)
	require.NoError(t, err)
	battle := loops.NewBattle(loops.NewField(ground), []int{0, 1}, loops.DefaultRules(), 3)
	for _, want := range []float64{1e300, -1e300, math.MaxFloat64} {
		battle.Command(0, loops.Command{Seq: 1, Want: want})
		battle.Step(loops.Tick)

		pilot := battle.Pilots()[0]
		assert.False(t, math.IsNaN(pilot.Want) || math.IsNaN(pilot.Heading) || math.IsNaN(pilot.X))
		assert.LessOrEqual(t, math.Abs(pilot.Want), math.Pi)
	}
}
