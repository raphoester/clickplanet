package send_flag_inputs_handler_test

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flagmatches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loopmatches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/send_flag_inputs_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/watch_match_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const accountHeader = "X-Measure-Account"

type ohio struct{}

func (ohio) Ground(context.Context, minigame.Province) ([]planes.WorldTile, float64, error) {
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

type noRoom struct{}

func (noRoom) State(minigame.AccountID) live.Practice { return live.Practice{} }

type accountFrom struct{}

func (accountFrom) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		return next(cpctx.AddLinkedToContext(cpctx.AddAccountToContext(ctx, req.Header().Get(accountHeader))), req)
	}
}

func (accountFrom) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

func (accountFrom) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		return next(cpctx.AddLinkedToContext(cpctx.AddAccountToContext(ctx, conn.RequestHeader().Get(accountHeader))), conn)
	}
}

type samples struct {
	mu     sync.Mutex
	values []time.Duration
}

func (s *samples) add(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values = append(s.values, d)
}

func (s *samples) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.values) == 0 {
		return "no samples"
	}
	sorted := slices.Clone(s.values)
	slices.Sort(sorted)
	at := func(q float64) time.Duration { return sorted[min(int(q*float64(len(sorted))), len(sorted)-1)] }
	over := 0
	for _, v := range sorted {
		if v > 100*time.Millisecond {
			over++
		}
	}
	return fmt.Sprintf("n=%d p50=%v p99=%v p99.9=%v max=%v over100ms=%d", len(sorted),
		at(0.5).Round(10*time.Microsecond), at(0.99).Round(10*time.Microsecond),
		at(0.999).Round(10*time.Microsecond), sorted[len(sorted)-1].Round(10*time.Microsecond), over)
}

// A tick is late by how much more its wall time leads its match time than the earliest tick of the same clock did.
type lateness struct {
	mu      sync.Mutex
	offsets map[string][]time.Duration
}

func (l *lateness) add(clock string, matchTime float64) {
	offset := time.Duration(time.Now().UnixNano()) - time.Duration(matchTime*1e9)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.offsets[clock] = append(l.offsets[clock], offset)
}

func (l *lateness) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	late := &samples{}
	for _, offsets := range l.offsets {
		earliest := slices.Min(offsets)
		for _, offset := range offsets {
			late.add(offset - earliest)
		}
	}
	return late.String()
}

type timedHub struct {
	*live.Hub

	ran *lateness
}

func (h *timedHub) Fan(match minigame.MatchID, shown live.Event, told []live.Told) {
	if tick, ok := shown.(live.FlagTick); ok {
		h.ran.add(match.String(), tick.Time)
	}
	h.Hub.Fan(match, shown, told)
}

type heap struct {
	next *heap
	_    [6]int64
}

// A live heap of small pointer nodes, as planet's map and the caches hold, and garbage at a steady rate.
func pressure(ctx context.Context, liveMB, garbageMBps int) func() {
	chains := liveMB << 20 / 64 / 1024
	held := make([]*heap, 0, chains)
	for range chains {
		var chain *heap
		for range 1024 {
			chain = &heap{next: chain}
		}
		held = append(held, chain)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		var sink [][]byte
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				for range garbageMBps {
					sink = append(sink, make([]byte, 10<<10))
				}
				if len(sink) > 2000 {
					sink = sink[:0]
				}
			}
		}
	}()
	return func() {
		<-done
		runtime.KeepAlive(held)
	}
}

// Other work in the process: each goroutine computes for 40 ms, then rests 60 ms.
func busy(ctx context.Context, n int) {
	for range n {
		go func() {
			sum := 0.0
			for ctx.Err() == nil {
				until := time.Now().Add(40 * time.Millisecond)
				for time.Now().Before(until) {
					sum += math.Sqrt(sum + 1)
				}
				time.Sleep(60 * time.Millisecond)
			}
			runtime.KeepAlive(sum)
		}()
	}
}

func cpuNow() time.Duration {
	var usage syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &usage)
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}

func envInt(name string, fallback int) int {
	if value, err := strconv.Atoi(os.Getenv(name)); err == nil {
		return value
	}
	return fallback
}

// MINIGAMES_MEASURE=1 go test -tags testing -run TestMeasureInputStalls -v ./internal/minigames/internal/minigamesv1controller/send_flag_inputs_handler/
// STALL_MATCHES, STALL_PILOTS (per match), STALL_SECONDS, STALL_HEAP_MB, STALL_GARBAGE_MBPS, STALL_BUSY, STALL_PROCS tune the load.
func TestMeasureInputStalls(t *testing.T) {
	if os.Getenv("MINIGAMES_MEASURE") == "" {
		t.Skip("set MINIGAMES_MEASURE=1 to measure input calls under load")
	}
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(envInt("STALL_PROCS", 2)))
	matchCount, perMatch, seconds := envInt("STALL_MATCHES", 8), envInt("STALL_PILOTS", 4), envInt("STALL_SECONDS", 30)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	stopPressure := pressure(ctx, envInt("STALL_HEAP_MB", 0), envInt("STALL_GARBAGE_MBPS", 0))
	busy(ctx, envInt("STALL_BUSY", 0))

	ran := &lateness{offsets: map[string][]time.Duration{}}
	hub := &timedHub{Hub: live.NewHub(), ran: ran}
	rules := flags.DefaultRules()
	rules.RoundSeconds = float64(seconds)
	flagMatches := flagmatches.New(ohio{}, hub, rules, cptime.SystemClock{})
	planeMatches := planematches.New(ohio{}, hub, planes.DefaultRules(), cptime.SystemClock{})
	loopMatches := loopmatches.New(ohio{}, hub, loops.DefaultRules(), cptime.SystemClock{})
	handled := &samples{}
	timing := connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			began := time.Now()
			defer func() { handled.add(time.Since(began)) }()
			return next(ctx, req)
		}
	})
	service := minigamesv1controller.MinigameService{
		SendFlagInputsHandler: send_flag_inputs_handler.New(flagMatches),
		ListenForEventsHandler: listen_for_events_handler.New(hub.Hub, listen_for_events_handler.Rooms{Planes: noRoom{}, Loops: noRoom{}, Flags: noRoom{}},
			planeMatches, loopMatches, flagMatches, time.Minute),
		WatchMatchHandler: watch_match_handler.New(hub.Hub, planeMatches, loopMatches, flagMatches,
			live.Caps{PerMatch: 50, Total: 200, PerAccount: 1, PerScope: 200}, time.Minute),
	}
	path, handler := minigamesv1connect.NewMinigameServiceHandler(service, connect.WithInterceptors(timing, accountFrom{}))
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	defer server.Close()
	transport := &http.Transport{MaxIdleConnsPerHost: 4 * matchCount * perMatch, MaxConnsPerHost: 0}
	defer transport.CloseIdleConnections()
	binary := minigamesv1connect.NewMinigameServiceClient(&http.Client{Transport: transport}, server.URL)

	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel()
	arrived := &lateness{offsets: map[string][]time.Duration{}}
	called := &samples{}
	ended := make(chan struct{}, matchCount)
	for m := range matchCount {
		setup := minigame.Setup{Match: minigame.NewMatchID(), Province: minigame.Province{Board: "earth-2", ID: 173}, Seed: uint64(m + 1)}
		for k, country := range []minigame.Country{"fr", "de"} {
			team := minigame.Team{Country: country}
			for p := range perMatch / 2 {
				team.Players = append(team.Players, minigame.AccountID{13: byte(m + 1), 14: byte(k + 1), 15: byte(p + 1)})
			}
			setup.Teams = append(setup.Teams, team)
		}
		wg.Go(func() {
			_, _ = flagMatches.Play(ctx, setup)
			ended <- struct{}{}
		})
		require.Eventually(t, func() bool { return flagMatches.Playing(setup.Teams[0].Players[0]) }, 5*time.Second, time.Millisecond)
		var pilots []minigame.AccountID
		for _, team := range setup.Teams {
			pilots = append(pilots, team.Players...)
		}
		for k, pilot := range pilots {
			slow := k == len(pilots)-1
			wg.Go(func() { listen(ctx, binary, pilot, slow, arrived) })
			wg.Go(func() { send(ctx, binary, setup.Match, pilot, k, called) })
		}
		watcher := minigame.AccountID{12: 1, 13: byte(m + 1)}
		wg.Go(func() { watch(ctx, binary, setup.Match, watcher) })
	}
	var before debug.GCStats
	debug.ReadGCStats(&before)
	var allocated runtime.MemStats
	runtime.ReadMemStats(&allocated)
	began, cpu := time.Now(), cpuNow()
	for range matchCount {
		select {
		case <-ended:
		case <-time.After(time.Duration(seconds+30) * time.Second):
			t.Fatal("a match did not end")
		}
	}
	var after debug.GCStats
	debug.ReadGCStats(&after)
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	rate := float64(stats.TotalAlloc-allocated.TotalAlloc) / 1e6 / time.Since(began).Seconds()
	cores := (cpuNow() - cpu).Seconds() / time.Since(began).Seconds()
	cancel()
	stopPressure()

	t.Logf("GOMAXPROCS=%d, %d matches of %d pilots, %d s, heap %d MB live + %d MB/s garbage, %d busy goroutines",
		runtime.GOMAXPROCS(0), matchCount, perMatch, seconds, envInt("STALL_HEAP_MB", 0), envInt("STALL_GARBAGE_MBPS", 0), envInt("STALL_BUSY", 0))
	pauses := slices.Clone(after.Pause[:min(len(after.Pause), int(after.NumGC-before.NumGC))])
	slices.Sort(pauses)
	var longest time.Duration
	if len(pauses) > 0 {
		longest = pauses[len(pauses)-1]
	}
	t.Logf("GC: %d cycles, pause total %v, longest pause %v, heap in use %d MB, %d MB from the OS, %.1f MB/s allocated, %.2f cores",
		after.NumGC-before.NumGC, after.PauseTotal-before.PauseTotal, longest, stats.HeapInuse>>20, stats.Sys>>20, rate, cores)
	t.Logf("SendFlagInputs in the handler: %s", handled)
	t.Logf("SendFlagInputs round trip:     %s", called)
	t.Logf("tick lateness at its fan-out:  %s", ran)
	t.Logf("tick lateness at a fast page:  %s", arrived)
}

func send(ctx context.Context, client minigamesv1connect.MinigameServiceClient, match minigame.MatchID, pilot minigame.AccountID, k int, called *samples) {
	ticker := time.NewTicker(time.Second / 15)
	defer ticker.Stop()
	seq := uint32(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			req := connect.NewRequest(&minigamesv1.SendFlagInputsRequest{MatchId: match.String()})
			for range 2 {
				seq++
				req.Msg.Commands = append(req.Msg.Commands, &minigamesv1.LoopCommand{Seq: seq, Want: math.Sin(float64(seq)/40+float64(k)) * math.Pi})
			}
			req.Header().Set(accountHeader, pilot.String())
			go func() {
				began := time.Now()
				if _, err := client.SendFlagInputs(ctx, req); err == nil {
					called.add(time.Since(began))
				}
			}()
		}
	}
}

func listen(ctx context.Context, client minigamesv1connect.MinigameServiceClient, pilot minigame.AccountID, slow bool, arrived *lateness) {
	req := connect.NewRequest(&minigamesv1.ListenForEventsRequest{})
	req.Header().Set(accountHeader, pilot.String())
	stream, err := client.ListenForEvents(ctx, req)
	if err != nil {
		return
	}
	defer func() { _ = stream.Close() }()
	for stream.Receive() {
		if slow {
			time.Sleep(150 * time.Millisecond)
			continue
		}
		if tick := stream.Msg().GetFlagTick(); tick != nil {
			arrived.add(pilot.String(), tick.GetTime())
		}
	}
}

func watch(ctx context.Context, client minigamesv1connect.MinigameServiceClient, match minigame.MatchID, watcher minigame.AccountID) {
	for ctx.Err() == nil {
		req := connect.NewRequest(&minigamesv1.WatchMatchRequest{MatchId: match.String()})
		req.Header().Set(accountHeader, watcher.String())
		stream, err := client.WatchMatch(ctx, req)
		if err != nil {
			return
		}
		for stream.Receive() {
			time.Sleep(200 * time.Millisecond)
		}
		_ = stream.Close()
		if stream.Err() == nil || connect.CodeOf(stream.Err()) == connect.CodeNotFound {
			return
		}
	}
}
