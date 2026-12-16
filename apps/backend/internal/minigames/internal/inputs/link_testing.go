//go:build testing

package inputs

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
)

const tick = time.Second / 30

type Point struct {
	X, Y  float64
	Alive bool
}

type World[C any] interface {
	At() Point
	Predict(pending []C, merged int) []Point
}

type Sim[C any] interface {
	Steer(seq uint32, at float64) C
	Command(c C)
	Freeze()
	Advance()
	Step()
	World() World[C]
}

type Link struct {
	Name       string
	RTT        time.Duration
	Jitter     time.Duration
	Loss       float64
	StallEvery time.Duration
	Stall      time.Duration
}

func Links() []Link {
	rtts := []time.Duration{40, 150, 250}
	links := make([]Link, 0, len(rtts))
	for _, rtt := range rtts {
		links = append(links, Link{
			Name: fmt.Sprintf("%d ms", rtt), RTT: rtt * time.Millisecond, Jitter: 30 * time.Millisecond, Loss: 0.01,
			StallEvery: 10 * time.Second, Stall: 300 * time.Millisecond,
		})
	}
	return links
}

type Run struct {
	Link    Link
	Replay  func(rtt time.Duration) int
	Lead    bool
	Seconds int
	Seed    uint64
}

type Snaps struct {
	Median float64
	P95    float64
	P99    float64
	Jumps  int
	Max    float64
	Count  int
	Lag    minigame.Lag
}

func (s Snaps) String() string {
	return fmt.Sprintf("median %.3f, p95 %.3f, p99 %.3f, max %.3f tiles; %d jumps over 0.1 tile in %d ticks (late %d, missed %d, gap %v)",
		s.Median, s.P95, s.P99, s.Max, s.Jumps, s.Count, s.Lag.Late, s.Lag.Missed, s.Lag.Gap)
}

func ReplayAll(time.Duration) int { return maxQueued }

type arrival[T any] struct {
	at    time.Duration
	value T
}

type sent[C any] struct {
	ack   uint32
	world World[C]
}

func OneATick[C any](kind Kind[C]) Policy[C] { return &oneATick[C]{kind: kind} }

type oneATick[C any] struct {
	kind  Kind[C]
	queue []C
	last  uint32
	heard bool
	ack   uint32
}

func (o *oneATick[C]) Ack() uint32 { return o.ack }

func (o *oneATick[C]) Lag() minigame.Lag { return minigame.Lag{} }

func (o *oneATick[C]) Receive(commands []C, _ time.Time) {
	for _, c := range commands {
		if o.heard && o.kind.Seq(c) <= o.last {
			continue
		}
		if len(o.queue) >= maxQueued {
			drop := o.kind.Drop(o.queue)
			o.queue = append(o.queue[:drop], o.queue[drop+1:]...)
		}
		o.queue = append(o.queue, c)
		o.last, o.heard = o.kind.Seq(c), true
	}
}

func (o *oneATick[C]) Next(time.Time, bool) Turn[C] {
	var played []C
	for len(o.queue) > 0 {
		played = []C{o.queue[0]}
		o.ack = o.kind.Seq(o.queue[0])
		o.queue = o.queue[1:]
		if len(o.queue) <= 3 {
			break
		}
	}
	return Turn[C]{Commands: played}
}

func Fly[C any](sim Sim[C], kind Kind[C], policy Policy[C], run Run) Snaps {
	random := rand.New(rand.NewPCG(run.Seed, run.Seed^0x9e3779b97f4a7c15)) //nolint:gosec // a replayable link.
	link := run.Link
	at := time.Date(2026, 12, 16, 20, 0, 0, 0, time.UTC)
	one := func() time.Duration {
		d := link.RTT/2 + time.Duration((random.Float64()*2-1)*float64(link.Jitter))
		return max(time.Millisecond, d)
	}
	stalled := func(when time.Duration) time.Duration {
		if link.StallEvery <= 0 || when < 0 {
			return when
		}
		start := when / link.StallEvery * link.StallEvery
		if start > 0 && when < start+link.Stall {
			return start + link.Stall
		}
		return when
	}

	end := time.Duration(run.Seconds) * time.Second
	clientAt := link.RTT / 2
	if run.Lead {
		clientAt = -link.RTT/2 - 2*tick
	}
	serverAt := -66 * tick
	var up []arrival[[]C]
	var down []arrival[sent[C]]
	var upLast, downLast time.Duration
	var unsent, pending []C
	var world World[C]
	var ack uint32
	predicted := map[uint32]Point{}
	var snaps []float64
	seq := uint32(0)
	clientTicks := 0
	replay := run.Replay(link.RTT)

	rebase := func() {
		if world == nil || len(pending) == 0 {
			return
		}
		merged := max(0, len(pending)-replay)
		points := world.Predict(pending, merged)
		for k, c := range pending {
			predicted[kind.Seq(c)] = points[k]
		}
	}

	for {
		next := min(clientAt, serverAt)
		if len(up) > 0 {
			next = min(next, up[0].at)
		}
		if len(down) > 0 {
			next = min(next, down[0].at)
		}
		if next > end {
			break
		}
		switch {
		case len(up) > 0 && up[0].at == next:
			commands := up[0].value
			up = up[1:]
			policy.Receive(commands, at.Add(next))
		case len(down) > 0 && down[0].at == next:
			got := down[0].value
			down = down[1:]
			world = got.world
			ack = max(ack, got.ack)
			pending = slices.DeleteFunc(pending, func(c C) bool { return kind.Seq(c) <= ack })
			if len(pending) == 0 {
				continue
			}
			newest := kind.Seq(pending[len(pending)-1])
			was, ok := predicted[newest]
			rebase()
			if now := predicted[newest]; ok && was.Alive && now.Alive {
				snaps = append(snaps, math.Hypot(now.X-was.X, now.Y-was.Y))
			}
		case serverAt == next:
			if serverAt >= 0 {
				turn := policy.Next(at.Add(next), sim.World().At().Alive)
				if turn.Hold {
					sim.Freeze()
				}
				for k, c := range turn.Commands {
					if k > 0 {
						sim.Advance()
					}
					sim.Command(c)
				}
				sim.Step()
				acked := policy.Ack()
				arrives := max(downLast, serverAt+one())
				downLast = arrives
				down = append(down, arrival[sent[C]]{at: arrives, value: sent[C]{ack: acked, world: sim.World()}})
			}
			serverAt += tick
		default:
			seq++
			c := sim.Steer(seq, float64(clientTicks)/30)
			clientTicks++
			unsent = append(unsent, c)
			pending = append(pending, c)
			if len(pending) > maxQueued+30 {
				pending = pending[1:]
			}
			rebase()
			if clientTicks%2 == 0 {
				for len(unsent) > 0 {
					batch := unsent[:min(16, len(unsent))]
					unsent = unsent[len(batch):]
					if random.Float64() < link.Loss {
						continue
					}
					arrives := max(upLast, stalled(clientAt+one()))
					upLast = arrives
					up = append(up, arrival[[]C]{at: arrives, value: slices.Clone(batch)})
				}
			}
			clientAt += tick
		}
	}
	slices.Sort(snaps)
	out := Snaps{Count: len(snaps), Lag: policy.Lag()}
	if len(snaps) > 0 {
		out.Median = snaps[len(snaps)/2]
		out.P95 = snaps[len(snaps)*95/100]
		out.P99 = snaps[len(snaps)*99/100]
		for _, snap := range snaps {
			if snap > 0.1 {
				out.Jumps++
			}
		}
		out.Max = snaps[len(snaps)-1]
	}
	return out
}
