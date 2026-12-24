package organism

import (
	"math"
	"slices"
)

// An advance buys one exposed layer. Only a chamber that incorporates
// the tile into its core will spend energy on reinforcing it.
const (
	AdvanceCost = 4
	maxAdvances = 6
)

type support struct {
	Pending int
	Rate    float64
}

func (s *support) observe() {
	s.Rate = Smooth(s.Rate, float64(s.Pending)/Period.Seconds(), Period, currentHalfLife)
	s.Pending = 0
	if s.Rate < .001 {
		s.Rate = 0
	}
}

// Count completed placements, never pledges, open tabs or refused clicks.
// One sustained supporter at 0.1/s lowers income by about 2.5 percent.
func (s support) adjust(percent int) int {
	return max(MinStrength, int(math.Round(float64(percent)*(1-min(.12, .25*s.Rate)))))
}

// Advises the host what it may sell before the next accepted beat. Keep
// the same rolling bound, braking, containment and reserved landing disk.
func (v *Invasion) Advances() (cost, left int) {
	e := v.event
	if e == nil || !e.outbreak() || v.Erupting() || v.Beat < OpeningBeats+CounterBeats || len(v.Cells) == 0 {
		return 0, 0
	}
	if v.Paused() || e.settings.Contain || e.response == Braking || len(v.Hearts) == 0 {
		return AdvanceCost, 0
	}
	room := e.windowLimit - len(v.Cells) - v.reservedGrowth()
	return AdvanceCost, max(0, min(room, maxAdvances-e.support.Pending))
}

// The host already took payment and checked the generation, links,
// defences and allowance. An impact earlier in the same journal might
// have changed the organism's response. Never re-price a committed play.
func (v *Invasion) ReplayAdvance(id uint32) bool {
	if v.event == nil || id == 0 || v.Cells[id] != nil || len(v.Hearts) == 0 || v.Paused() || v.Erupting() {
		return false
	}
	near := v.ground.Neighbours(id)
	if !slices.ContainsFunc(near, func(n uint32) bool { return v.Cells[n] != nil }) {
		return false
	}
	c := &Cell{HP: 1, Thin: true, Born: v.Beat, Hit: v.Beat}
	for _, n := range near {
		if v.Hearts[n] != nil && (c.Core == 0 || n < c.Core) {
			c.Core, c.Source = n, n
		}
	}
	v.Cells[id] = c
	delete(v.Freed, id)
	if v.motion != nil {
		delete(v.motion.division.Vacated, id)
	}
	v.event.support.Pending++
	return true
}
