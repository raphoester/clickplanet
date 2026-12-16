package planematches

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/inputs"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

type planeSim struct {
	dogfight *planes.Dogfight
}

func (s *planeSim) Steer(seq uint32, at float64) planes.Command {
	want := 1.4*math.Sin(0.55*at) + 0.9*math.Sin(1.7*at+1) + 0.3*at
	return planes.Command{Seq: seq, Steers: []float64{want}, View: at}
}

func (s *planeSim) Command(c planes.Command) { s.dogfight.Command(0, c) }

func (s *planeSim) Freeze() { s.dogfight.Freeze(0) }

func (s *planeSim) Advance() {
	for range planes.TickSteps {
		s.dogfight.Advance(0, planes.Tick/planes.TickSteps)
	}
}

func (s *planeSim) Step() {
	rival := s.dogfight.Planes()[1]
	s.dogfight.Command(1, planes.Command{Steers: []float64{rival.Heading + 1.5}})
	for range planes.TickSteps {
		s.dogfight.Step(planes.Tick / planes.TickSteps)
	}
	s.dogfight.Thaw()
}

func (s *planeSim) World() inputs.World[planes.Command] {
	return planeWorld{dogfight: s.dogfight.Clone()}
}

type planeWorld struct {
	dogfight *planes.Dogfight
}

func planePoint(d *planes.Dogfight) inputs.Point {
	p := d.Planes()[0]
	return inputs.Point{X: p.X, Y: p.Y, Alive: p.Alive}
}

func (w planeWorld) At() inputs.Point { return planePoint(w.dogfight) }

func (w planeWorld) Predict(pending []planes.Command, merged int) []inputs.Point {
	d := w.dogfight.Clone()
	out := make([]inputs.Point, len(pending))
	for k, c := range pending {
		d.Command(0, c)
		if k >= merged {
			for range planes.TickSteps {
				d.Advance(0, planes.Tick/planes.TickSteps)
			}
		}
		out[k] = planePoint(d)
	}
	return out
}

func TestAPlaneOnALaggyLinkIsNotSnappedBack(t *testing.T) {
	world, spacing, err := square{}.Ground(t.Context(), minigame.Province{})
	require.NoError(t, err)
	ground, err := planes.NewGround(world, spacing, 2, planes.DefaultRules().TilesPerPlayer)
	require.NoError(t, err)
	start := time.Date(2026, 12, 16, 20, 0, 0, 0, time.UTC)
	for _, link := range inputs.Links() {
		sim := &planeSim{dogfight: planes.NewDogfight(ground, 2, []int{1, 2}, planes.DefaultRules(), 7)}
		snaps := inputs.Fly[planes.Command](sim, kind{}, inputs.New[planes.Command](kind{}, start), inputs.Run{
			Link: link, Replay: inputs.ReplayAll, Seconds: 60, Seed: 3,
		})
		t.Logf("plane %s: %s", link.Name, snaps)
		assert.Less(t, snaps.P99, 0.05, link.Name)
	}
}
