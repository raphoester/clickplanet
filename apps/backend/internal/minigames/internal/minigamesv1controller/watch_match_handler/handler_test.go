package watch_match_handler_test

import (
	"context"
	"fmt"
	"math"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flagmatches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loopmatches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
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
	loops   *loopmatches.Matches
	flags   *flagmatches.Matches
	setup   minigame.Setup
}

func worldOf(t *testing.T, seconds float64) world {
	t.Helper()
	rules := planes.DefaultRules()
	rules.RoundSeconds = seconds
	loopRules := loops.DefaultRules()
	loopRules.RoundSeconds = seconds
	flagRules := flags.DefaultRules()
	flagRules.RoundSeconds = seconds
	hub := live.NewHub()
	return world{
		hub: hub, matches: planematches.New(square{}, hub, rules, cptime.SystemClock{}),
		loops: loopmatches.New(square{}, hub, loopRules, cptime.SystemClock{}),
		flags: flagmatches.New(square{}, hub, flagRules, cptime.SystemClock{}),
		setup: minigame.Setup{
			Match: minigame.NewMatchID(), Province: minigame.Province{Board: "earth-2", ID: 173}, Seed: 7,
			Teams: []minigame.Team{{Country: "fr", Players: []minigame.AccountID{ada}}, {Country: "de", Players: []minigame.AccountID{bob}}},
		},
	}
}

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
	return watch_match_handler.New(w.hub, w.matches, w.loops, w.flags, caps, time.Minute)
}

var roomy = live.Caps{PerMatch: 50, Total: 200, PerAccount: 1, PerScope: 200}

func TestAWatcherGetsTheMatchAsItIsEachTickAndTheEndThenTheStreamCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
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
	})
}

func TestAWatcherOfALoopMatchGetsItsStartEachTickAndTheEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := worldOf(t, 1)
		ended := make(chan error, 1)
		go func() {
			_, err := w.loops.Play(t.Context(), w.setup)
			ended <- err
		}()
		require.Eventually(t, func() bool { return w.loops.Playing(ada) }, 2*time.Second, time.Millisecond)
		stream := &heard{}

		err := handlerOf(w, roomy).Watch(t.Context(), eve, w.setup.Match, stream)

		require.NoError(t, err)
		require.NoError(t, <-ended)
		events := stream.all()
		started := events[1].GetLoopMatch()
		require.NotNil(t, started)
		assert.True(t, started.GetWatching())
		assert.Len(t, started.GetHomes(), 2)
		assert.Len(t, started.GetTrails(), 2)
		assert.Len(t, started.GetOwners(), len(started.GetGround().GetCells()))
		ticks := 0
		for _, event := range events[2 : len(events)-1] {
			if tick := event.GetLoopTick(); tick != nil {
				ticks++
				assert.Len(t, tick.GetPilots(), 2)
			}
		}
		assert.Greater(t, ticks, 30)
		require.NotNil(t, events[len(events)-1].GetMatchOver())
	})
}

func TestAWatcherWhoOpensMidMatchGetsTheMatchAsItIsNow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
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
	})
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
	handler := handlerOf(w, live.Caps{PerMatch: 1, Total: 10, PerAccount: 1, PerScope: 10})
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
	caps := live.Caps{PerMatch: 5, Total: 1, PerAccount: 1, PerScope: 5}
	watching, err := hub.Watch(minigame.NewMatchID(), live.Watcher{Account: eve}, caps)
	require.NoError(t, err)
	defer watching.Stop()

	_, err = hub.Watch(minigame.NewMatchID(), live.Watcher{Account: sam}, caps)

	assert.ErrorIs(t, err, live.ErrServerFull)
}

func TestTheEndOfAMatchEndsEveryWatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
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
	})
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
	one, err := hub.Watch(match, live.Watcher{Account: eve}, roomy)
	require.NoError(t, err)
	defer one.Stop()
	two, err := hub.Watch(match, live.Watcher{Account: sam}, roomy)
	require.NoError(t, err)
	defer two.Stop()

	hub.Show(match, live.MatchTick{Match: match, Time: 1.5, Planes: make([]planes.Plane, 3)})

	first, second := <-one.Frames, <-two.Frames
	assert.Same(t, first, second)
}

func TestAnAccountsNewWatchEndsItsOlderOneWhichHearsWhy(t *testing.T) {
	w := worldOf(t, 3)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	w.play(ctx, t)
	handler := handlerOf(w, roomy)
	older := make(chan error, 1)
	go func() { older <- handler.Watch(ctx, eve, w.setup.Match, &heard{}) }()
	require.Eventually(t, func() bool { return w.hub.Watchers(w.setup.Match) == 1 }, time.Second, time.Millisecond)

	go func() { _ = handler.Watch(ctx, eve, w.setup.Match, &heard{}) }()

	select {
	case err := <-older:
		assert.Equal(t, connect.CodeAborted, connect.CodeOf(err))
		assert.ErrorIs(t, err, live.ErrReplaced)
	case <-time.After(2 * time.Second):
		t.Fatal("the account's older watch stayed open")
	}
	assert.Equal(t, 1, w.hub.Watchers(w.setup.Match))
}

func TestAnAddressHoldsAtMostItsWatchesAndAnotherAddressStillWatches(t *testing.T) {
	hub := live.NewHub()
	match := minigame.NewMatchID()
	caps := live.Caps{PerMatch: 50, Total: 200, PerAccount: 1, PerScope: 3}
	for k := range 3 {
		watching, err := hub.Watch(match, live.Watcher{Account: minigame.AccountID{14: 7, 15: byte(k)}, Scope: "203.0.113.7"}, caps)
		require.NoError(t, err)
		t.Cleanup(watching.Stop)
	}

	_, err := hub.Watch(match, live.Watcher{Account: eve, Scope: "203.0.113.7"}, caps)

	assert.ErrorIs(t, err, live.ErrAddressFull)
	elsewhere, err := hub.Watch(match, live.Watcher{Account: eve, Scope: "2001:db8:1::/64"}, caps)
	require.NoError(t, err)
	defer elsewhere.Stop()
	assert.Equal(t, 4, hub.Watchers(match))
}

func TestAnAccountReopeningFromAFullAddressReplacesItsOwnWatch(t *testing.T) {
	hub := live.NewHub()
	match := minigame.NewMatchID()
	caps := live.Caps{PerMatch: 50, Total: 200, PerAccount: 1, PerScope: 1}
	older, err := hub.Watch(match, live.Watcher{Account: eve, Scope: "203.0.113.7"}, caps)
	require.NoError(t, err)

	newer, err := hub.Watch(match, live.Watcher{Account: eve, Scope: "203.0.113.7"}, caps)

	require.NoError(t, err)
	defer newer.Stop()
	_, open := <-older.Frames
	assert.False(t, open)
	assert.True(t, older.Replaced())
	assert.False(t, newer.Replaced())
	assert.Equal(t, 1, hub.Watchers(match))
}

func TestAJSONClientIsToldAWatchIsBinary(t *testing.T) {
	w := worldOf(t, 3)
	req := connect.NewRequest(&minigamesv1.WatchMatchRequest{MatchId: w.setup.Match.String()})
	req.Header().Set("Content-Type", "application/connect+json")

	err := handlerOf(w, roomy).WatchMatch(t.Context(), req, nil)

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.ErrorIs(t, err, watch_match_handler.ErrJSON)
}

func TestAFlagWatchOpensMidMatchAndEndsWithTheRanking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := worldOf(t, 1)
		ended := make(chan error, 1)
		go func() {
			_, err := w.flags.Play(t.Context(), w.setup)
			ended <- err
		}()
		time.Sleep(2700 * time.Millisecond)
		require.NoError(t, w.flags.Send(w.setup.Match, ada, []flags.Command{{Seq: 8, Want: 1}}))
		handler := handlerOf(w, roomy)
		err := handler.Watch(t.Context(), ada, w.setup.Match, &heard{})
		require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
		stream := &heard{}

		require.NoError(t, handler.Watch(t.Context(), eve, w.setup.Match, stream))

		require.NoError(t, <-ended)
		events := stream.all()
		require.Len(t, events, 18)
		assert.NotNil(t, events[0].GetHeartbeat())
		started := events[1].GetFlagMatch()
		require.NotNil(t, started)
		assert.True(t, started.GetWatching())
		assert.InDelta(t, 0.5, started.GetTime(), 1e-9)
		assert.Len(t, started.GetPilots(), 2)
		assert.Len(t, started.GetTrail(), int(started.GetState().GetTrailCount()))
		for i, event := range events[2 : len(events)-1] {
			tick := event.GetFlagTick()
			require.NotNil(t, tick)
			assert.InDelta(t, 0.5+float64(i+1)*flags.Tick, tick.GetTime(), 1e-9)
			assert.Zero(t, tick.GetAck())
			assert.Equal(t, uint32(1), tick.GetWatchers())
			assert.Len(t, tick.GetState().GetPilots(), 2)
			assert.Len(t, tick.GetState().GetScores(), 2)
		}
		assert.Len(t, events[len(events)-1].GetMatchOver().GetStandings(), 2)
		assert.Zero(t, w.hub.Watchers(w.setup.Match))
	})
}

type openingFlagWatch struct{ hub *live.Hub }

func (w openingFlagWatch) Watch(id minigame.MatchID, _ minigame.AccountID) (live.FlagStarted, error) {
	// The match advances between subscribing to the hub and reading the start.
	for i := 1; i <= 3; i++ {
		w.hub.Show(id, live.FlagTick{Match: id, Time: float64(i) * flags.Tick, State: flags.State{
			Objective: flags.Objective{Hook: flags.Point{X: float64(i)}, TrailCount: i},
		}})
	}
	w.hub.EndWatch(id)
	return live.FlagStarted{
		Match: id, Watching: true, Time: 2 * flags.Tick,
		State: flags.State{Objective: flags.Objective{Hook: flags.Point{X: 2}, TrailCount: 2, Trail: []flags.Point{{X: 1}, {X: 2}}}},
	}, nil
}

func TestAFlagWatcherAppendsOnlyHooksAfterTheSnapshot(t *testing.T) {
	w := worldOf(t, 1)
	handler := watch_match_handler.New(w.hub, w.matches, w.loops, openingFlagWatch{hub: w.hub}, roomy, time.Minute)
	stream := &heard{}

	require.NoError(t, handler.Watch(t.Context(), eve, w.setup.Match, stream))

	events := stream.all()
	require.Len(t, events, 3)
	assert.Len(t, events[1].GetFlagMatch().GetTrail(), 2)
	assert.InDelta(t, 3, events[2].GetFlagTick().GetState().GetHook().GetX(), 1e-9)
}
