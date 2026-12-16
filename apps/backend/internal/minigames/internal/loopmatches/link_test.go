package loopmatches

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/inputs"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

type loopSim struct {
	battle *loops.Battle
}

func wander(at float64) float64 {
	return 1.4*math.Sin(0.55*at) + 0.9*math.Sin(1.7*at+1) + 0.3*at
}

func (s *loopSim) Steer(seq uint32, at float64) loops.Command {
	return loops.Command{Seq: seq, Want: wander(at)}
}

func (s *loopSim) Command(c loops.Command) { s.battle.Command(0, c) }

func (s *loopSim) Freeze() { s.battle.Freeze(0) }

func (s *loopSim) Advance() { s.battle.Advance(0, loops.Tick) }

func (s *loopSim) Step() {
	rival := s.battle.Pilots()[1]
	s.battle.Command(1, loops.Command{Want: rival.Heading + 1.5})
	s.battle.Step(loops.Tick)
	s.battle.Thaw()
}

func (s *loopSim) World() inputs.World[loops.Command] { return loopWorld{battle: s.battle.Clone()} }

type loopWorld struct {
	battle *loops.Battle
}

func pointOf(p loops.Pilot) inputs.Point {
	return inputs.Point{X: p.X, Y: p.Y, Alive: p.Alive}
}

func (w loopWorld) At() inputs.Point { return pointOf(w.battle.Pilots()[0]) }

func (w loopWorld) Predict(pending []loops.Command, merged int) []inputs.Point {
	b := w.battle.Clone()
	out := make([]inputs.Point, len(pending))
	for k, c := range pending {
		b.Command(0, c)
		if k >= merged {
			b.Advance(0, loops.Tick)
		}
		out[k] = pointOf(b.Pilots()[0])
	}
	return out
}

func newLoopSim(t *testing.T) *loopSim {
	world, spacing, err := square{}.Ground(t.Context(), minigame.Province{})
	require.NoError(t, err)
	ground, err := planes.NewGround(world, spacing, 2, loops.DefaultRules().TilesPerPlayer)
	require.NoError(t, err)
	return &loopSim{battle: loops.NewBattle(loops.NewField(ground), []int{0, 1}, loops.DefaultRules(), 7)}
}

func oldLoopPage(rtt time.Duration) int {
	return int(math.Ceil((min(rtt.Seconds(), 0.5)+0.087)*30)) + 4
}

func TestALoopPilotOnALaggyLinkIsNotSnappedBack(t *testing.T) {
	start := time.Date(2026, 12, 16, 20, 0, 0, 0, time.UTC)
	for _, link := range inputs.Links() {
		before := inputs.Fly[loops.Command](newLoopSim(t), kind{}, inputs.OneATick[loops.Command](kind{}), inputs.Run{
			Link: link, Replay: oldLoopPage, Lead: true, Seconds: 60, Seed: 3,
		})
		after := inputs.Fly[loops.Command](newLoopSim(t), kind{}, inputs.New[loops.Command](kind{}, start), inputs.Run{
			Link: link, Replay: inputs.ReplayAll, Lead: true, Seconds: 60, Seed: 3,
		})
		t.Logf("loop %s before: %s", link.Name, before)
		t.Logf("loop %s after:  %s", link.Name, after)
		assert.Less(t, after.P99, 0.05, link.Name)
		assert.Less(t, after.Jumps*3, before.Jumps, link.Name)
	}
}
