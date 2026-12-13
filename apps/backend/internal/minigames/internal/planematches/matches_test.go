package planematches

import (
	"context"
	"math"
	"sync"
	"testing"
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
	assert.False(t, ranking[0].Forfeited)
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
}

func TestATeamSilentForTenSecondsForfeitsAndRanksLast(t *testing.T) {
	clock := cptime.NewFixedClock(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC))
	hub := &heard{events: map[minigame.AccountID][]live.Event{}}
	m := New(square{}, hub, planes.DefaultRules(), clock)
	setup := setupOf()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go fly(ctx, m, setup, bob)
	go func() {
		for !m.Playing(bob) {
			time.Sleep(time.Millisecond)
		}
		for range 4 {
			time.Sleep(300 * time.Millisecond)
			clock.Advance(3 * time.Second)
		}
	}()

	ranking, err := m.Play(t.Context(), setup)

	require.NoError(t, err)
	assert.Equal(t, minigame.Country("de"), ranking[0].Country)
	assert.Equal(t, minigame.Country("fr"), ranking[1].Country)
	assert.True(t, ranking[1].Forfeited)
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
	assert.Len(t, found.seats[0].queue, 3)
}
