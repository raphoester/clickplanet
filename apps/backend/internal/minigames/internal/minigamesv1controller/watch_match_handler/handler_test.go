package watch_match_handler_test

import (
	"context"
	"fmt"
	"math"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/watch_match_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches"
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

var (
	ada = minigame.AccountID{15: 1}
	bob = minigame.AccountID{15: 2}
	eve = minigame.AccountID{15: 3}
	sam = minigame.AccountID{15: 4}
)

type heard struct {
	mu     sync.Mutex
	events []*minigamesv1.MinigameEvent
}

// Send reads each event back from its bytes, as a page does: a shared frame holds only its encoding.
func (h *heard) Send(event *minigamesv1.MinigameEvent) error {
	wire, err := proto.Marshal(event)
	if err != nil {
		return fmt.Errorf("an event the stream cannot write: %w", err)
	}
	read := &minigamesv1.MinigameEvent{}
	if err := proto.Unmarshal(wire, read); err != nil {
		return fmt.Errorf("bytes a page cannot read: %w", err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events = append(h.events, read)
	return nil
}

func (h *heard) all() []*minigamesv1.MinigameEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]*minigamesv1.MinigameEvent(nil), h.events...)
}

type world struct {
	hub     *live.Hub
	matches *planematches.Matches
	setup   minigame.Setup
}

func worldOf(t *testing.T, seconds float64) world {
	t.Helper()
	rules := planes.DefaultRules()
	rules.RoundSeconds = seconds
	hub := live.NewHub()
	return world{
		hub: hub, matches: planematches.New(square{}, hub, rules, cptime.SystemClock{}),
		setup: minigame.Setup{
			Match: minigame.NewMatchID(), Province: minigame.Province{Board: "earth-2", ID: 173}, Seed: 7,
			Teams: []minigame.Team{{Country: "fr", Players: []minigame.AccountID{ada}}, {Country: "de", Players: []minigame.AccountID{bob}}},
		},
	}
}

// play starts the match and waits until it runs; the returned channel gives its end.
func (w world) play(ctx context.Context, t *testing.T) <-chan error {
	t.Helper()
	ended := make(chan error, 1)
	go func() {
		_, err := w.matches.Play(ctx, w.setup)
		ended <- err
	}()
	require.Eventually(t, func() bool { return w.matches.Playing(ada) }, 2*time.Second, time.Millisecond)
	return ended
}

func handlerOf(w world, caps live.Caps) watch_match_handler.WatchMatchHandler {
	return watch_match_handler.New(w.hub, w.matches, caps, time.Minute)
}

var roomy = live.Caps{PerMatch: 50, Total: 200}

func TestAWatcherGetsTheMatchAsItIsEachTickAndTheEndThenTheStreamCloses(t *testing.T) {
	w := worldOf(t, 1)
	ended := w.play(t.Context(), t)
	stream := &heard{}

	err := handlerOf(w, roomy).Watch(t.Context(), eve, w.setup.Match, stream)

	require.NoError(t, err)
	require.NoError(t, <-ended)
	events := stream.all()
	require.GreaterOrEqual(t, len(events), 4)
	assert.NotNil(t, events[0].GetHeartbeat())
	started := events[1].GetPlaneMatch()
	require.NotNil(t, started)
	assert.True(t, started.GetWatching())
	assert.Len(t, started.GetPilots(), 2)
	ticks := 0
	for _, event := range events[2 : len(events)-1] {
		if tick := event.GetPlaneTick(); tick != nil {
			ticks++
			assert.Len(t, tick.GetPlanes(), 2)
			assert.Zero(t, tick.GetAck())
			assert.Equal(t, uint32(1), tick.GetWatchers())
		}
	}
	assert.Greater(t, ticks, 30)
	over := events[len(events)-1].GetMatchOver()
	require.NotNil(t, over)
	assert.Len(t, over.GetStandings(), 2)
	assert.Zero(t, w.hub.Watchers(w.setup.Match))
}

func TestAWatcherWhoOpensMidMatchGetsTheMatchAsItIsNow(t *testing.T) {
	w := worldOf(t, 6)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	w.play(ctx, t)
	time.Sleep(time.Duration((planematches.IntroSeconds + 0.5) * float64(time.Second)))
	stream := &heard{}
	watching, stop := context.WithCancel(t.Context())
	stop()

	require.NoError(t, handlerOf(w, roomy).Watch(watching, eve, w.setup.Match, stream))

	started := stream.all()[1].GetPlaneMatch()
	require.NotNil(t, started)
	assert.Greater(t, started.GetTime(), 0.0)
	assert.True(t, started.GetWatching())
}

func TestTheMatchsPilotsHearHowManyWatch(t *testing.T) {
	w := worldOf(t, 3)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	pilot, stop := w.hub.Listen(ada)
	defer stop()
	w.play(ctx, t)
	for _, watcher := range []minigame.AccountID{eve, sam} {
		go func() { _ = handlerOf(w, roomy).Watch(ctx, watcher, w.setup.Match, &heard{}) }()
	}

	require.Eventually(t, func() bool {
		for event := range pilot {
			if tick, ok := event.(live.MatchTick); ok {
				return tick.Watchers == 2
			}
		}
		return false
	}, 2*time.Second, time.Millisecond)
}

func TestAWatcherCannotSendACommand(t *testing.T) {
	w := worldOf(t, 3)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	w.play(ctx, t)
	go func() { _ = handlerOf(w, roomy).Watch(ctx, eve, w.setup.Match, &heard{}) }()
	require.Eventually(t, func() bool { return w.hub.Watchers(w.setup.Match) == 1 }, time.Second, time.Millisecond)

	err := w.matches.Send(w.setup.Match, eve, []planes.Command{{Seq: 1, Steers: []float64{1}}})

	assert.ErrorIs(t, err, planematches.ErrNotInMatch)
}

func TestAPilotDoesNotWatchItsOwnMatch(t *testing.T) {
	w := worldOf(t, 3)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	w.play(ctx, t)

	err := handlerOf(w, roomy).Watch(t.Context(), ada, w.setup.Match, &heard{})

	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	assert.Zero(t, w.hub.Watchers(w.setup.Match))
}

func TestAMatchNotRunningHereIsNotFound(t *testing.T) {
	w := worldOf(t, 3)

	err := handlerOf(w, roomy).Watch(t.Context(), eve, minigame.NewMatchID(), &heard{})

	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	assert.Zero(t, w.hub.Watchers(w.setup.Match))
}

func TestAFullMatchRefusesTheNextWatcherAndALeaverFreesItsPlace(t *testing.T) {
	w := worldOf(t, 3)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	w.play(ctx, t)
	handler := handlerOf(w, live.Caps{PerMatch: 1, Total: 10})
	first, leave := context.WithCancel(ctx)
	left := make(chan error, 1)
	go func() { left <- handler.Watch(first, eve, w.setup.Match, &heard{}) }()
	require.Eventually(t, func() bool { return w.hub.Watchers(w.setup.Match) == 1 }, time.Second, time.Millisecond)

	err := handler.Watch(ctx, sam, w.setup.Match, &heard{})

	assert.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
	assert.ErrorIs(t, err, live.ErrMatchFull)
	leave()
	require.NoError(t, <-left)
	assert.Zero(t, w.hub.Watchers(w.setup.Match))
	go func() { _ = handler.Watch(ctx, sam, w.setup.Match, &heard{}) }()
	assert.Eventually(t, func() bool { return w.hub.Watchers(w.setup.Match) == 1 }, time.Second, time.Millisecond)
}

func TestTheServerRefusesAWatcherOverItsTotal(t *testing.T) {
	hub := live.NewHub()
	_, stop, err := hub.Watch(minigame.NewMatchID(), live.Caps{PerMatch: 5, Total: 1})
	require.NoError(t, err)
	defer stop()

	_, _, err = hub.Watch(minigame.NewMatchID(), live.Caps{PerMatch: 5, Total: 1})

	assert.ErrorIs(t, err, live.ErrServerFull)
}

func TestTheEndOfAMatchEndsEveryWatch(t *testing.T) {
	w := worldOf(t, 1)
	ended := w.play(t.Context(), t)
	streams := make([]*heard, 5)
	done := make(chan error, len(streams))
	for k := range streams {
		streams[k] = &heard{}
		go func() {
			done <- handlerOf(w, roomy).Watch(t.Context(), minigame.AccountID{14: 9, 15: byte(k)}, w.setup.Match, streams[k])
		}()
	}

	require.NoError(t, <-ended)
	for range streams {
		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(2 * time.Second):
			t.Fatal("a watch stream stayed open after the match's end")
		}
	}
	for _, stream := range streams {
		events := stream.all()
		assert.NotNil(t, events[len(events)-1].GetMatchOver())
	}
}

func TestAMatchCalledOffTellsItsWatchersAndEndsTheirStreams(t *testing.T) {
	w := worldOf(t, 30)
	ctx, cancel := context.WithCancel(t.Context())
	w.play(ctx, t)
	stream := &heard{}
	done := make(chan error, 1)
	go func() { done <- handlerOf(w, roomy).Watch(t.Context(), eve, w.setup.Match, stream) }()
	require.Eventually(t, func() bool { return w.hub.Watchers(w.setup.Match) == 1 }, time.Second, time.Millisecond)

	cancel()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("a watch stream stayed open after its match was called off")
	}
	events := stream.all()
	assert.NotNil(t, events[len(events)-1].GetMatchCalledOff())
}

func TestEveryWatcherHearsTheSameBytes(t *testing.T) {
	hub := live.NewHub()
	match := minigame.NewMatchID()
	one, stopOne, err := hub.Watch(match, roomy)
	require.NoError(t, err)
	defer stopOne()
	two, stopTwo, err := hub.Watch(match, roomy)
	require.NoError(t, err)
	defer stopTwo()

	hub.Show(match, live.MatchTick{Match: match, Time: 1.5, Planes: make([]planes.Plane, 3)})

	first, second := <-one, <-two
	assert.Same(t, first, second)
}
