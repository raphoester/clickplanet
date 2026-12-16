package flags

import "math"

const (
	substep = 0.1
	tether  = 1.55
)

// Every pilot can grab the hook, including on a tight turn. Keep a little
// more than a tether of actual substeps for each of them, even before pickup.
type flight struct {
	path    [32]Point
	written int
}

func (b *Battle) land(at Point) bool {
	c := b.field.TileAt(at.X, at.Y)
	return c >= 0 && b.field.Piece[c]
}

func (b *Battle) fly(i int) {
	p, f := &b.state.Pilots[i], &b.flights[i]
	if b.before(p.SpinUntil) {
		p.Heading = wrap(p.Heading + 2*math.Pi*Tick/b.rules.Spin)
		return
	}
	// A carrier can turn inside a pursuer. Compensate for the larger
	// turn radius during a burst, too. See flightRules in motion.ts.
	turn := b.rules.TurnRate * Tick
	distance := b.rules.Speed * Tick
	if i == b.state.Carrier {
		if b.before(b.state.GustUntil) {
			distance *= 1.55
			turn *= 1.6
		} else {
			turn *= 1.25
		}
	} else if p.Boosted {
		distance *= b.rules.Boost
	}
	pull := wrap(p.Want - p.Heading)
	if math.Abs(pull) <= turn || (pull*p.Side > 0 && math.Abs(pull) < math.Pi/2) {
		p.Side = 0
	}
	// A corner can turn a pilot past pi from its aim. Reversing the
	// steering then circles straight back into the corner.
	if pull*p.Side > 0 {
		pull = -p.Side * turn
	}
	p.Heading = wrap(p.Heading + max(-turn, min(turn, pull)))
	steps := max(1, int(math.Ceil(distance/substep)))
	step := distance / float64(steps)
	dx, dy := math.Cos(p.Heading)*step, math.Sin(p.Heading)*step
	for range steps {
		if !b.land(Point{p.X + dx, p.Y + dy}) {
			p.Heading, p.Side = b.slide(p, p.Side, step)
			dx, dy = math.Cos(p.Heading)*step, math.Sin(p.Heading)*step
		}
		f.advance(p, dx, dy)
	}
}

func (f *flight) advance(p *Pilot, dx, dy float64) {
	f.path[f.written%len(f.path)] = p.point()
	f.written++
	p.X, p.Y = p.X+dx, p.Y+dy
}

// As in Loop, look ahead on the first contact and remember the way round
// the wall. Picking the nearest exit afresh can alternate in a corner.
func (b *Battle) slide(p *Pilot, side, step float64) (float64, float64) {
	best, cost, way := p.Heading, math.Inf(1), 0.0
	signs, steps := []float64{1, -1}, 24
	if side != 0 {
		signs, steps = []float64{side}, 48
	}
	for k := 1; k <= steps; k++ {
		for _, sign := range signs {
			heading := p.Heading + sign*float64(k)*0.13
			x, y := math.Cos(heading), math.Sin(heading)
			if !b.land(Point{p.X + x*step, p.Y + y*step}) {
				continue
			}
			if side != 0 {
				return wrap(heading), sign
			}
			v := math.Abs(wrap(heading - p.Want))
			if !b.land(Point{p.X + x*1.2, p.Y + y*1.2}) {
				v += 2
			}
			if v < cost {
				best, cost, way = heading, v, sign
			}
		}
	}
	return wrap(best), way
}

func (b *Battle) hook(i int) Point {
	p, f := &b.state.Pilots[i], &b.flights[i]
	at := p.point()
	left := tether
	for k := 1; k <= min(f.written, len(f.path)); k++ {
		back := f.path[(f.written-k)%len(f.path)]
		d := math.Hypot(back.X-at.X, back.Y-at.Y)
		if d >= left {
			hook := Point{at.X + (back.X-at.X)*left/d, at.Y + (back.Y-at.Y)*left/d}
			// A substep can clip the very tip of an empty hex.
			if b.land(hook) {
				return hook
			}
			return at
		}
		left -= d
		at = back
	}
	return at
}

func wrap(angle float64) float64 { return math.Atan2(math.Sin(angle), math.Cos(angle)) }
