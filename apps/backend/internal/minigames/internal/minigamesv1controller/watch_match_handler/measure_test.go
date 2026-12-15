package watch_match_handler_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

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
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/watch_match_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	accountHeader = "X-Measure-Account"
	settle        = 2 * time.Second
	window        = 8 * time.Second
)

type noRoom struct{}

func (noRoom) State(minigame.AccountID) live.Practice { return live.Practice{} }

func cpuNow(t *testing.T) time.Duration {
	t.Helper()
	var usage syscall.Rusage
	require.NoError(t, syscall.Getrusage(syscall.RUSAGE_SELF, &usage))
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}

func steer(ctx context.Context, m *planematches.Matches, match minigame.MatchID, account minigame.AccountID, k int) {
	ticker := time.NewTicker(time.Second / 15)
	defer ticker.Stop()
	seq := uint32(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			commands := make([]planes.Command, 2)
			for c := range commands {
				seq++
				heading := math.Sin(float64(seq)/40+float64(k)) * math.Pi
				commands[c] = planes.Command{Seq: seq, Steers: []float64{heading}, Bombs: int(seq % 45 / 44)}
			}
			_ = m.Send(match, account, commands)
		}
	}
}

func TestMeasureWatchersOfAFourCountryFiveAFiveMatch(t *testing.T) {
	if os.Getenv("MINIGAMES_MEASURE") == "" {
		t.Skip("set MINIGAMES_MEASURE=1 to measure watchers of a 4-country 5v5")
	}
	rules := planes.DefaultRules()
	rules.RoundSeconds = 120
	hub := live.NewHub()
	matches := planematches.New(square{}, hub, rules, cptime.SystemClock{})
	loopMatches := loopmatches.New(square{}, hub, loops.DefaultRules(), cptime.SystemClock{})
	flagMatches := flagmatches.New(square{}, hub, flags.DefaultRules(), cptime.SystemClock{})
	service := minigamesv1controller.MinigameService{
		ListenForEventsHandler: listen_for_events_handler.New(hub, listen_for_events_handler.Rooms{Planes: noRoom{}, Loops: noRoom{}, Flags: noRoom{}},
			matches, loopMatches, flagMatches, time.Minute),
		WatchMatchHandler: watch_match_handler.New(hub, matches, loopMatches, flagMatches,
			live.Caps{PerMatch: 50, Total: 200, PerAccount: 1, PerScope: 200}, time.Minute),
	}
	path, handler := minigamesv1connect.NewMinigameServiceHandler(service, connect.WithInterceptors(accountFrom{}))
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	defer server.Close()

	setup := minigame.Setup{Match: minigame.NewMatchID(), Province: minigame.Province{Board: "earth-2", ID: 173}, Seed: 7}
	pilots := make([]string, 0, 20)
	for k, country := range []minigame.Country{"fr", "de", "it", "es"} {
		team := minigame.Team{Country: country}
		for p := range 5 {
			account := minigame.AccountID{14: byte(k + 1), 15: byte(p + 1)}
			team.Players = append(team.Players, account)
			pilots = append(pilots, account.String())
		}
		setup.Teams = append(setup.Teams, team)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { _, _ = matches.Play(ctx, setup) }()
	require.Eventually(t, func() bool { return matches.Playing(setup.Teams[0].Players[0]) }, 5*time.Second, time.Millisecond)
	for k, account := range pilotsOf(setup) {
		go steer(ctx, matches, setup.Match, account, k)
	}
	time.Sleep(time.Duration(planematches.IntroSeconds * float64(time.Second)))

	measure := func(streams []string) (float64, map[string]float64) {
		child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMeasureReader$", "-test.v") //nolint:gosec // the test binary itself.
		child.Env = append(os.Environ(), "MEASURE_READER=1", "MEASURE_URL="+server.URL, "MEASURE_MATCH="+setup.Match.String(),
			"MEASURE_STREAMS="+strings.Join(streams, ","))
		var out bytes.Buffer
		child.Stdout = &out
		require.NoError(t, child.Start())
		time.Sleep(settle)
		cpu, wall := cpuNow(t), time.Now()
		time.Sleep(window)
		cpu, elapsed := cpuNow(t)-cpu, time.Since(wall)
		require.NoError(t, child.Wait(), out.String())
		perStream := map[string]float64{}
		for _, line := range strings.Split(out.String(), "\n") {
			if rest, ok := strings.CutPrefix(line, "READ "); ok {
				mode, value, _ := strings.Cut(strings.TrimSpace(rest), " ")
				perStream[mode], _ = strconv.ParseFloat(value, 64)
			}
		}
		return 100 * cpu.Seconds() / elapsed.Seconds(), perStream
	}
	listening := make([]string, 0, len(pilots))
	for _, pilot := range pilots {
		listening = append(listening, "listen:"+pilot)
	}

	base, _ := measure(nil)
	t.Logf("the match alone, no stream: %.2f%% of a core", base)
	flown, read := measure(listening)
	t.Logf("its 20 pilots' streams: %.2f%% of a core, %.3f%% each, %.1f KB/s each", flown, (flown-base)/20, read["listen"]/1e3)
	for _, n := range []int{1, 10, 50} {
		streams := append([]string(nil), listening...)
		for range n {
			streams = append(streams, "watch:"+uuid.NewString())
		}
		share, read := measure(streams)
		t.Logf("pilots and %2d watchers: %.2f%% of a core, %.3f%% each watcher, %.1f KB/s each watcher (%.1f each pilot)",
			n, share, (share-flown)/float64(n), read["watch"]/1e3, read["listen"]/1e3)
	}
}

type accountFrom struct{}

func (accountFrom) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc { return next }

func (accountFrom) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

func (accountFrom) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		ctx = cpctx.AddLinkedToContext(cpctx.AddAccountToContext(ctx, conn.RequestHeader().Get(accountHeader)))
		return next(ctx, conn)
	}
}

func pilotsOf(setup minigame.Setup) []minigame.AccountID {
	var pilots []minigame.AccountID
	for _, team := range setup.Teams {
		pilots = append(pilots, team.Players...)
	}
	return pilots
}

func TestMeasureReader(t *testing.T) {
	if os.Getenv("MEASURE_READER") == "" {
		t.Skip("run by TestMeasureWatchersOfAFourCountryFiveAFiveMatch")
	}
	var streams []string
	if all := os.Getenv("MEASURE_STREAMS"); all != "" {
		streams = strings.Split(all, ",")
	}
	read := map[string]*atomic.Int64{"listen": {}, "watch": {}}
	opened := map[string]int{}
	client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: len(streams) + 1}}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	for _, stream := range streams {
		mode, account, _ := strings.Cut(stream, ":")
		opened[mode]++
		procedure := minigamesv1connect.MinigameServiceWatchMatchProcedure
		var request proto.Message = &minigamesv1.WatchMatchRequest{MatchId: os.Getenv("MEASURE_MATCH")}
		if mode == "listen" {
			procedure = minigamesv1connect.MinigameServiceListenForEventsProcedure
			request = &minigamesv1.ListenForEventsRequest{}
		}
		body, err := proto.Marshal(request)
		require.NoError(t, err)
		envelope := make([]byte, 5, 5+len(body))
		binary.BigEndian.PutUint32(envelope[1:], uint32(len(body))) //nolint:gosec // a small request.
		envelope = append(envelope, body...)
		go func() {
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, os.Getenv("MEASURE_URL")+procedure, bytes.NewReader(envelope)) //nolint:gosec // the measure's own server.
			if err != nil {
				return
			}
			req.Header.Set("Content-Type", "application/connect+proto")
			req.Header.Set(accountHeader, account)
			resp, err := client.Do(req) //nolint:gosec // the measure's own server.
			if err != nil {
				return
			}
			defer func() { _ = resp.Body.Close() }()
			buffer := make([]byte, 64<<10)
			for {
				n, err := resp.Body.Read(buffer)
				read[mode].Add(int64(n))
				if err != nil {
					_, _ = io.Copy(io.Discard, resp.Body)
					return
				}
			}
		}()
	}
	time.Sleep(settle)
	from := map[string]int64{}
	for mode, n := range read {
		from[mode] = n.Load()
	}
	time.Sleep(window)
	for mode, n := range read {
		if opened[mode] > 0 {
			fmt.Printf("READ %s %.0f\n", mode, float64(n.Load()-from[mode])/window.Seconds()/float64(opened[mode]))
		}
	}
}
