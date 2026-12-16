package planematches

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
)

func setupOf() minigame.Setup {
	return minigame.Setup{
		Match: minigame.NewMatchID(), Province: minigame.Province{Board: "earth-2", ID: 173}, Seed: 7,
		Teams: []minigame.Team{{Country: "fr", Players: []minigame.AccountID{ada}}, {Country: "de", Players: []minigame.AccountID{bob}}},
	}
}

func shortRules() planes.Rules {
	rules := planes.DefaultRules()
	rules.RoundSeconds = 1
	return rules
}

func fly(ctx context.Context, m *Matches, setup minigame.Setup, account minigame.AccountID) {
	ticker := time.NewTicker(time.Second / 30)
	defer ticker.Stop()
	seq := uint32(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			seq++
			_ = m.Send(setup.Match, account, []planes.Command{{Seq: seq, Steers: []float64{float64(seq) / 10}, Bombs: int(seq % 2)}})
		}
	}
}

func TestTwoPilotsPlayARoundToAStrictRanking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := &heard{events: map[minigame.AccountID][]live.Event{}}
		m := New(square{}, hub, shortRules(), cptime.SystemClock{})
		setup := setupOf()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go fly(ctx, m, setup, ada)
		go fly(ctx, m, setup, bob)

		ranking, err := m.Play(t.Context(), setup)

		require.NoError(t, err)
		require.Len(t, ranking, 2)
		assert.ElementsMatch(t, []minigame.Country{"fr", "de"}, []minigame.Country{ranking[0].Country, ranking[1].Country})
		events := hub.of(ada)
		started, ok := events[0].(live.MatchStarted)
		require.True(t, ok)
		assert.Equal(t, 0, started.Plane)
		assert.InDelta(t, -IntroSeconds, started.Time, 1e-9)
		over, ok := events[len(events)-1].(live.MatchOver)
		require.True(t, ok)
		assert.Equal(t, ranking, over.Ranking)
		var acked uint32
		for _, event := range events {
			if tick, ok := event.(live.MatchTick); ok {
				acked = max(acked, tick.Ack)
			}
		}
		assert.Positive(t, acked)
		assert.False(t, m.Playing(ada))
	})
}

func TestASilentPilotKeepsItsSeatAndComesBackBeforeTheRoundEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := &heard{events: map[minigame.AccountID][]live.Event{}}
		rules := planes.DefaultRules()
		rules.RoundSeconds = 3
		m := New(square{}, hub, rules, cptime.SystemClock{})
		setup := setupOf()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go fly(ctx, m, setup, bob)
		go func() {
			for !m.Playing(ada) {
				time.Sleep(time.Millisecond)
			}
			time.Sleep(time.Duration((IntroSeconds + 2) * float64(time.Second)))
			fly(ctx, m, setup, ada)
		}()

		ranking, err := m.Play(t.Context(), setup)

		require.NoError(t, err)
		require.Len(t, ranking, 2)
		assert.ElementsMatch(t, []minigame.Country{"fr", "de"}, []minigame.Country{ranking[0].Country, ranking[1].Country})
		var ticks []live.MatchTick
		for _, event := range hub.of(ada) {
			if tick, ok := event.(live.MatchTick); ok && tick.Time >= 0 {
				ticks = append(ticks, tick)
			}
		}
		require.NotEmpty(t, ticks)
		assert.GreaterOrEqual(t, ticks[len(ticks)-1].Time, rules.RoundSeconds-planes.Tick)
		silent := func(at float64) planes.Plane {
			for _, tick := range ticks {
				if tick.Time >= at {
					return tick.Planes[0]
				}
			}
			return planes.Plane{}
		}
		assert.Greater(t, math.Hypot(silent(1.8).X-silent(1).X, silent(1.8).Y-silent(1).Y), 3.0)
		assert.Zero(t, silent(1.8).Cmd)
		assert.Positive(t, ticks[len(ticks)-1].Ack)
	})
}

func TestAPlayerInAMatchCannotStartAnother(t *testing.T) {
	m := New(square{}, &heard{events: map[minigame.AccountID][]live.Event{}}, planes.DefaultRules(), cptime.SystemClock{})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { _, _ = m.Play(ctx, setupOf()) }()
	for !m.Playing(ada) {
		time.Sleep(time.Millisecond)
	}

	_, err := m.Play(t.Context(), setupOf())

	assert.ErrorIs(t, err, ErrInMatch)
}

func TestSendRefusesWhatAPageNeverSends(t *testing.T) {
	m := New(square{}, &heard{events: map[minigame.AccountID][]live.Event{}}, planes.DefaultRules(), cptime.SystemClock{})
	setup := setupOf()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { _, _ = m.Play(ctx, setup) }()
	for !m.Playing(ada) {
		time.Sleep(time.Millisecond)
	}

	assert.ErrorIs(t, m.Send(setup.Match, ada, []planes.Command{{Seq: 1, Steers: []float64{math.NaN()}}}), ErrBadCommand)
	assert.ErrorIs(t, m.Send(setup.Match, ada, []planes.Command{{Seq: 1, Bombs: 99}}), ErrBadCommand)
	assert.ErrorIs(t, m.Send(setup.Match, ada, make([]planes.Command, MaxCommands+1)), ErrTooManyInOne)
	assert.ErrorIs(t, m.Send(minigame.NewMatchID(), ada, []planes.Command{{Seq: 1}}), ErrNotInMatch)
	assert.ErrorIs(t, m.Send(setup.Match, minigame.AccountID{15: 9}, []planes.Command{{Seq: 1}}), ErrNotInMatch)
	require.NoError(t, m.Send(setup.Match, ada, []planes.Command{{Seq: 1}, {Seq: 2}}))
	require.NoError(t, m.Send(setup.Match, ada, []planes.Command{{Seq: 2}, {Seq: 3}}))

	found, _ := m.of(ada)
	found.mu.Lock()
	defer found.mu.Unlock()
	assert.Len(t, found.seats[0].inputs.Queue(), 3)
}

func TestAMatchStoppedBeforeItsEndIsCalledOffForItsPilots(t *testing.T) {
	hub := &heard{events: map[minigame.AccountID][]live.Event{}}
	m := New(square{}, hub, planes.DefaultRules(), cptime.SystemClock{})
	setup := setupOf()
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		assert.Eventually(t, func() bool { return m.Playing(ada) }, time.Second, time.Millisecond)
		cancel()
	}()

	_, err := m.Play(ctx, setup)

	require.ErrorIs(t, err, context.Canceled)
	for _, pilot := range []minigame.AccountID{ada, bob} {
		events := hub.of(pilot)
		require.NotEmpty(t, events)
		assert.Equal(t, live.Event(live.MatchCalledOff{Match: setup.Match}), events[len(events)-1])
		for _, event := range events {
			_, over := event.(live.MatchOver)
			assert.False(t, over, "a called-off match has no result")
		}
	}
	assert.False(t, m.Playing(ada), "its players are free")
}
