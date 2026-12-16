package flagmatches

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/minigamemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type chaseTick struct {
	Wire    []byte
	Ack     [4]uint32
	Arrival [4]float64
	Sent    [4]uint32
	Played  [4][]flags.Command
}

type chaseTrace struct {
	Start    []byte
	Ticks    []chaseTick
	Commands [4][]flags.Command
}

type chaseBatch struct {
	arrival, reply float64
	commands       []flags.Command
}

type chasePilot struct {
	rtt       float64
	random    *rand.PCG
	calls     []chaseBatch
	confirmed uint32
	view      int
	want      float64
	home      flags.Point
}

func (l *chasePilot) draw() float64 {
	const scale = 1 << 53
	return float64(l.random.Uint64()%scale) / scale
}

func (l *chasePilot) delay() float64 {
	return l.rtt/2 + l.draw()*60 - 30
}

func (l *chasePilot) deliver(now float64, m *match, i int) {
	for k := range l.calls {
		c := &l.calls[k]
		if c.arrival <= now {
			m.inputs[i].Receive(c.commands, m.clock.Now())
			c.arrival = math.Inf(1)
		}
		if c.reply <= now {
			l.confirmed = max(l.confirmed, c.commands[len(c.commands)-1].Seq)
		}
	}
	l.calls = slices.DeleteFunc(l.calls, func(c chaseBatch) bool { return c.reply <= now })
}

func (l *chasePilot) steer(i, tick int, state flags.State) flags.Command {
	p := state.Pilots[i]
	c := flags.Command{Seq: uint32(tick), Want: l.want}
	if p.SpinUntil > float64(l.view)*flags.Tick+1e-9 {
		return c
	}
	if tick%9 == 1 {
		target := state.Hook
		switch {
		case state.Carrier == i:
			target = l.home
			if math.Hypot(p.X-target.X, p.Y-target.Y) < 3 {
				l.home.X, l.home.Y = -target.Y, target.X
			}
			if state.Gust != nil {
				target = *state.Gust
			}
		case state.Carrier >= 0:
			carrier := state.Pilots[state.Carrier]
			lead := 4 * l.draw()
			target.X += lead * math.Cos(carrier.Heading)
			target.Y += lead * math.Sin(carrier.Heading)
			if state.Volley != nil && math.Hypot(p.X-state.Volley.X, p.Y-state.Volley.Y) < 15 {
				target = *state.Volley
			} else if len(state.Shields) > 0 && math.Hypot(p.X-state.Shields[0].X, p.Y-state.Shields[0].Y) < 15 {
				target = state.Shields[0]
			}
		}
		l.want = math.Atan2(target.Y-p.Y, target.X-p.X) + (l.draw()-0.5)*0.25
		c.Want = l.want
		now := float64(l.view)*flags.Tick + 1e-9
		switch {
		case p.GustCharges > 0 && p.GustUntil <= now:
			c.Activate = flags.GustPickup
		case p.ShieldCharges > 0 && p.ShieldUntil <= now:
			c.Activate = flags.ShieldPickup
		case p.FireCharges > 0 && p.FireUntil <= now:
			c.Activate = flags.FirePickup
		}
	}
	return c
}

func chaseGround(t *testing.T) ([]planes.WorldTile, float64) {
	t.Helper()
	var ground struct {
		Provinces []struct {
			Name        string
			Spacing     float64
			Inside, Rim []float64
		}
	}
	require.NoError(t, json.Unmarshal(planes.TestProvinces, &ground))
	ohio := ground.Provinces[1]
	require.Equal(t, "Ohio", ohio.Name)
	world := make([]planes.WorldTile, 0, (len(ohio.Inside)+len(ohio.Rim))/2)
	for k, points := range [][]float64{ohio.Inside, ohio.Rim} {
		for i := 0; i < len(points); i += 2 {
			lat, lon := points[i]*math.Pi/180, points[i+1]*math.Pi/180
			point := planes.Vec3{X: math.Cos(lat) * math.Sin(lon), Y: math.Sin(lat), Z: math.Cos(lat) * math.Cos(lon)}
			world = append(world, planes.WorldTile{Point: point, Inside: k == 0})
		}
	}
	return world, ohio.Spacing
}

func chaseArrival(pilot int, at float64) float64 {
	if pilot == 3 && at >= 60000 && at < 61200 {
		return 61200
	}
	return at
}

func TestFourPilotChase(t *testing.T) {
	setup := minigame.Setup{Seed: 7, Teams: []minigame.Team{
		{Country: "fr", Players: []minigame.AccountID{ada}},
		{Country: "de", Players: []minigame.AccountID{bob}},
		{Country: "it", Players: []minigame.AccountID{cy}},
		{Country: "br", Players: []minigame.AccountID{eve}},
	}}
	world, spacing := chaseGround(t)
	clock := cptime.NewFixedClock(time.Unix(1, 0))
	m, err := newMatch(setup, world, spacing, flags.DefaultRules(), live.NewHub(), clock)
	require.NoError(t, err)
	m.ticks = 0
	wire := func(event live.Event) []byte {
		data, err := proto.Marshal(minigamemessage.Event(event))
		require.NoError(t, err)
		return data
	}
	trace := chaseTrace{Start: wire(m.started(0))}
	states := []flags.State{m.battle.State()}
	var links [4]chasePilot
	for i, rtt := range []float64{60, 74, 90, 150} {
		p := states[0].Pilots[i]
		links[i] = chasePilot{
			rtt: rtt, random: rand.NewPCG(uint64(i+1), 42),
			want: p.Want, home: flags.Point{X: p.X * 1.6, Y: p.Y * 1.6},
		}
	}
	knocks := 0
	for tick := 1; tick <= int(m.battle.Rules().RoundSeconds*tickRate); tick++ {
		now := float64(tick) * 1000 / tickRate
		clock.Advance(time.Second / tickRate)
		for i := range links {
			links[i].deliver(now, m, i)
		}
		var frame chaseTick
		var missed [4]int
		for i, buffer := range m.inputs {
			frame.Played[i] = buffer.Queue()
			missed[i] = buffer.Lag().Missed
		}
		m.tick()
		s := m.battle.State()
		states = append(states, s)
		frame.Wire = wire(live.FlagTick{Time: m.matchTime(), State: s})
		for i := range links {
			l := &links[i]
			if s.Pilots[i].SpinUntil > states[tick-1].Pilots[i].SpinUntil {
				knocks++
			}
			frame.Ack[i] = m.inputs[i].Ack()
			queued := frame.Played[i]
			frame.Played[i] = queued[:len(queued)-len(m.inputs[i].Queue())]
			if m.inputs[i].Lag().Missed > missed[i] {
				frame.Played[i] = []flags.Command{{Want: states[tick-1].Pilots[i].Want}}
			}
			down := now + l.delay()
			if l.draw() < 0.015 {
				down += 100
			}
			frame.Arrival[i] = chaseArrival(i, down)
			for l.view < len(trace.Ticks) && trace.Ticks[l.view].Arrival[i] <= now {
				l.view++
			}
			trace.Commands[i] = append(trace.Commands[i], l.steer(i, tick, states[l.view]))
			commands := trace.Commands[i]
			if tick%2 == 1 && len(l.calls) < 8 {
				first := max(int(l.confirmed), len(commands)-MaxCommands)
				frame.Sent[i] = commands[first].Seq
				arrival := now + l.delay()
				if l.draw() < 0.025 {
					arrival += 130
				}
				arrival = chaseArrival(i, arrival)
				l.calls = append(l.calls, chaseBatch{
					arrival: arrival, reply: chaseArrival(i, arrival+l.delay()), commands: commands[first:],
				})
			}
		}
		trace.Ticks = append(trace.Ticks, frame)
	}
	require.True(t, m.over)
	require.Greater(t, knocks, 40)
	require.Positive(t, m.inputs[3].Lag().Missed)
	for i, buffer := range m.inputs {
		require.Positive(t, buffer.Lag().Late)
		t.Logf("pilot %d: %+v", i, buffer.Lag())
	}
	path := os.Getenv("FLAG_CHASE_TRACE")
	if path == "" {
		return
	}
	data, err := json.Marshal(trace)
	require.NoError(t, err)
	dir, err := os.OpenRoot(filepath.Dir(path))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, dir.Close()) })
	require.NoError(t, dir.WriteFile(filepath.Base(path), data, 0o600))
}
