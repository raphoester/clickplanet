package flagmatches

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/inputs"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

func squareGround(t *testing.T) *planes.Ground {
	t.Helper()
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
	ground, err := planes.NewGround(world, gap*math.Pi/180, 2, flags.DefaultRules().TilesPerPlayer)
	require.NoError(t, err)
	return ground
}

type flagSim struct {
	battle *flags.Battle
}

func (s *flagSim) Steer(seq uint32, at float64) flags.Command {
	return flags.Command{Seq: seq, Want: 1.4*math.Sin(0.55*at) + 0.9*math.Sin(1.7*at+1) + 0.3*at}
}

func (s *flagSim) Command(c flags.Command) { s.battle.Command(0, c) }

func (s *flagSim) Freeze() { s.battle.Freeze(0) }

func (s *flagSim) Advance() { s.battle.Advance(0) }

func (s *flagSim) Step() {
	rival := s.battle.State().Pilots[1]
	s.battle.Command(1, flags.Command{Want: rival.Heading + 1.5})
	s.battle.Step(flags.Tick)
	s.battle.Thaw()
}

func (s *flagSim) World() inputs.World[flags.Command] { return flagWorld{battle: s.battle.Clone()} }

type flagWorld struct {
	battle *flags.Battle
}

func flagPoint(b *flags.Battle) inputs.Point {
	p := b.State().Pilots[0]
	return inputs.Point{X: p.X, Y: p.Y, Alive: true}
}

func (w flagWorld) At() inputs.Point { return flagPoint(w.battle) }

func (w flagWorld) Predict(pending []flags.Command, merged int) []inputs.Point {
	b := w.battle.Clone()
	out := make([]inputs.Point, len(pending))
	for k, c := range pending {
		b.Command(0, c)
		if k >= merged {
			b.Advance(0)
		}
		out[k] = flagPoint(b)
	}
	return out
}

func oldFlagPage(time.Duration) int { return 9 }

func TestAFlagPilotOnALaggyLinkIsNotSnappedBack(t *testing.T) {
	start := time.Date(2026, 12, 16, 20, 0, 0, 0, time.UTC)
	ground := squareGround(t)
	for _, link := range inputs.Links() {
		before := inputs.Fly[flags.Command](&flagSim{battle: flags.NewBattle(ground, []int{0, 1}, flags.DefaultRules(), 7)}, kind{}, inputs.OneATick[flags.Command](kind{}), inputs.Run{
			Link: link, Replay: oldFlagPage, Seconds: 60, Seed: 3,
		})
		after := inputs.Fly[flags.Command](&flagSim{battle: flags.NewBattle(ground, []int{0, 1}, flags.DefaultRules(), 7)}, kind{}, inputs.New[flags.Command](kind{}, start), inputs.Run{
			Link: link, Replay: inputs.ReplayAll, Seconds: 60, Seed: 3,
		})
		t.Logf("flag %s before: %s", link.Name, before)
		t.Logf("flag %s after:  %s", link.Name, after)
		assert.Less(t, after.P99, 0.05, link.Name)
		assert.Less(t, after.Jumps*3, before.Jumps, link.Name)
	}
}
