package minigamemessage

import (
	"context"
	"math"
	"os"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type ohioSized struct{}

func (ohioSized) Ground(context.Context, minigame.Province) ([]planes.WorldTile, float64, error) {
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

type wire struct {
	mu    sync.Mutex
	bytes map[minigame.AccountID]int
	ticks map[minigame.AccountID]int
}

func (w *wire) Tell(account minigame.AccountID, event live.Event) {
	size := proto.Size(Event(event))
	w.mu.Lock()
	defer w.mu.Unlock()
	w.bytes[account] += size
	if _, ok := event.(live.MatchTick); ok {
		w.ticks[account]++
	}
}

func cpuNow(t *testing.T) time.Duration {
	var usage syscall.Rusage
	require.NoError(t, syscall.Getrusage(syscall.RUSAGE_SELF, &usage))
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}

func TestMeasureAMinuteOfOneMatch(t *testing.T) {
	if os.Getenv("MINIGAMES_MEASURE") == "" {
		t.Skip("set MINIGAMES_MEASURE=1 to measure a 60 s match")
	}
	ada, bob := minigame.AccountID{15: 1}, minigame.AccountID{15: 2}
	rules := planes.DefaultRules()
	rules.RoundSeconds = 60
	heard := &wire{bytes: map[minigame.AccountID]int{}, ticks: map[minigame.AccountID]int{}}
	m := planematches.New(ohioSized{}, heard, rules, cptime.SystemClock{})
	setup := minigame.Setup{
		Match: minigame.NewMatchID(), Province: minigame.Province{Board: "earth-2", ID: 173}, Seed: 7,
		Teams: []minigame.Team{{Country: "fr", Players: []minigame.AccountID{ada}}, {Country: "de", Players: []minigame.AccountID{bob}}},
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	for k, account := range []minigame.AccountID{ada, bob} {
		go func() {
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
					_ = m.Send(setup.Match, account, commands)
				}
			}
		}()
	}

	cpu, wall := cpuNow(t), time.Now()
	ranking, err := m.Play(t.Context(), setup)
	cpu, elapsed := cpuNow(t)-cpu, time.Since(wall)

	require.NoError(t, err)
	require.Len(t, ranking, 2)
	minutes := elapsed.Minutes()
	t.Logf("match %.1f s, CPU %.0f ms (%.2f%% of one core, flyers included)", elapsed.Seconds(), float64(cpu.Milliseconds()), 100*cpu.Seconds()/elapsed.Seconds())
	for name, account := range map[string]minigame.AccountID{"ada": ada, "bob": bob} {
		t.Logf("%s: %d ticks, %.0f KB of protobuf, %.2f MB a minute", name, heard.ticks[account], float64(heard.bytes[account])/1e3, float64(heard.bytes[account])/1e6/minutes)
	}
}
