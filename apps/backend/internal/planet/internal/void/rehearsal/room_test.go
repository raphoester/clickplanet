package rehearsal

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab/terrain"
)

var board = sync.OnceValues(terrain.Europe)

func group() *lab.Options {
	return &lab.Options{Others: 12, Effort: 40, Tactics: lab.Mixed, Pattern: lab.Steady, Seed: 77}
}

func apply(t *testing.T, room *Room, action string, players *lab.Options, controls *organism.Settings) Status {
	t.Helper()
	s, err := room.Control(Order{Revision: room.Read().Revision, Action: action, Players: players, Controls: controls})
	if err != nil {
		t.Fatal(action, err)
	}
	return s
}

func TestOrdersNeverRestartOrDoubleApply(t *testing.T) {
	r := New(board)
	idle := r.Read()
	if idle.Phase != "idle" || idle.Revision == "" {
		t.Fatal(idle)
	}
	first := apply(t, r, "start", group(), nil)
	if first.Area != 1 || first.Phase != "eruption" || first.Revision == idle.Revision {
		t.Fatal(first)
	}
	for range 13 {
		r.tick()
	}
	partial := apply(t, r, "pause", nil, nil)
	if !partial.Rules.Paused || partial.Area != 16 || partial.Rules.SporeIn != 2 {
		t.Fatal(partial)
	}
	if _, err := r.Control(Order{Revision: first.Revision, Action: "stop"}); !errors.Is(err, ErrStale) {
		t.Fatal(err)
	}
	for range 20 {
		r.tick()
	}
	if !reflect.DeepEqual(r.Read(), partial) {
		t.Fatal("paused event advanced")
	}
	tuned := apply(t, r, "tune", nil, &organism.Settings{Strength: 150, Contain: true})
	if tuned.Effective != 150 || tuned.Rules.Automatic || !tuned.Rules.Paused || tuned.Area != partial.Area {
		t.Fatal(tuned)
	}
	playing := apply(t, r, "resume", nil, nil)
	for range 47 {
		r.tick()
	}
	combat := r.Read()
	if combat.Phase != "combat" || combat.Revision != playing.Revision || combat.Rules.GrowthLeft != 0 || combat.Area != organism.OpeningSize || combat.Counts.Clicks != 0 {
		t.Fatal(combat)
	}
	players := group()
	players.Others, players.Effort = 25, 0
	changed := apply(t, r, "players", players, nil)
	for range 600 {
		r.tick()
	}
	latest := r.Read()
	if latest.Rules.Automatic || latest.Area != combat.Area || latest.Counts.Clicks == 0 || latest.Counts.Strikes != 0 || latest.Revision != changed.Revision {
		t.Fatal(latest)
	}
	if len(latest.Samples) != samples || latest.Samples[samples-1].Elapsed-latest.Samples[0].Elapsed != 2*time.Minute {
		t.Fatal("window", latest.Samples)
	}
	latest.Samples[1].Area = 0
	latest.Changes[0].Action = "bad"
	if s := r.Read(); s.Samples[1].Area == 0 || s.Changes[0].Action == "bad" {
		t.Fatal("a read modified history")
	}
	end := apply(t, r, "stop", nil, nil)
	if end.Phase != "stopped" || end.Area != 0 || end.Hearts != 0 || end.Peak != organism.OpeningSize || r.match != nil {
		t.Fatal(end)
	}
	restart := apply(t, r, "start", group(), nil)
	if _, err := r.Control(Order{Action: "stop", Revision: changed.Revision}); !errors.Is(err, ErrStale) || r.Read().Revision != restart.Revision {
		t.Fatal("late stop applied to new run", err)
	}
}

func TestFailedOrdersAreAtomic(t *testing.T) {
	r := New(board)
	bad := group()
	bad.Effort = 101
	check := func(order Order, want error) {
		t.Helper()
		was := r.Read()
		order.Revision = was.Revision
		if _, err := r.Control(order); !errors.Is(err, want) || !reflect.DeepEqual(r.Read(), was) {
			t.Fatalf("expected %v, got %v", want, err)
		}
	}
	check(Order{Action: "stop"}, ErrState)
	check(Order{Action: "start", Players: bad}, lab.ErrOptions)
	check(Order{Action: "start", Players: group(), Controls: &organism.Settings{Strength: organism.MaxStrength + 1}}, organism.ErrSettings)
	apply(t, r, "start", group(), nil)
	check(Order{Action: "start", Players: group()}, ErrState)
	check(Order{Action: "resume"}, ErrState)
	check(Order{Action: "unknown"}, ErrOrder)
	check(Order{Action: "tune"}, ErrOrder)
	check(Order{Action: "players", Players: bad}, ErrOrder)
	check(Order{Action: "pause", Players: group()}, ErrOrder)
	other := group()
	other.Pattern = lab.Rally
	check(Order{Action: "players", Players: other}, ErrOrder)
	check(Order{Action: "tune", Controls: &organism.Settings{}}, organism.ErrSettings)
}

func TestOneRevisionAdmitsOneOrderWhileTimePasses(t *testing.T) {
	r := New(board)
	s := apply(t, r, "start", group(), nil)
	results := make(chan error, 20)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			r.Read()
			r.tick()
			_, err := r.Control(Order{Revision: s.Revision, Action: "tune", Controls: &organism.Settings{Strength: 80 + i}})
			results <- err
		})
	}
	wg.Wait()
	close(results)
	count := 0
	for err := range results {
		if err == nil {
			count++
		} else if !errors.Is(err, ErrStale) {
			t.Fatal(err)
		}
	}
	if count != 1 || r.Read().Elapsed != 20*lab.Tick {
		t.Fatal(count, r.Read())
	}
}

func TestExpiryAndVictoryRequireANewOrder(t *testing.T) {
	r := New(board)
	p := group()
	p.Pattern, p.Others, p.Effort, p.Tactics = lab.Rally, 25, 100, lab.Focused
	apply(t, r, "start", p, nil)
	for range 720 {
		r.tick()
	}
	if s := r.Read(); s.Phase != "defeated" || s.Area != 0 || s.Rules.Defences < 1 || s.Rules.Hold != 0 || s.Counts.Kills < 12 {
		t.Fatal(s)
	}
	apply(t, r, "start", p, nil)
	r.match.Ticks = int(duration/lab.Tick) - 1
	r.tick()
	if r.Read().Phase != "expired" || r.match != nil {
		t.Fatal("run continued after the deadline")
	}
}

func TestRunnerAdvancesWithoutReadersAndExits(t *testing.T) {
	r := New(board)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan struct{})
	go func() { defer close(done); r.Run(ctx) }()
	apply(t, r, "start", group(), nil)
	tick := time.NewTicker(lab.Tick)
	defer tick.Stop()
	timeout := time.After(5 * time.Second)
	for r.Read().Elapsed == 0 {
		select {
		case <-timeout:
			t.Fatal("no server tick")
		case <-tick.C:
		}
	}
	cancel()
	select {
	case <-time.After(time.Second):
		t.Fatal("runner did not exit")
	case <-done:
	}
}
