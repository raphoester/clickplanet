package flags

import "math"

const (
	collision = 1.65
	recovery  = 1.2
)

func (b *Battle) collide() {
	s := &b.state
	for k, i := range b.order {
		for _, j := range b.order[k+1:] {
			if b.teams[i] == b.teams[j] {
				continue
			}
			first, second := &s.Pilots[i], &s.Pilots[j]
			pair := min(i, j)*len(b.teams) + max(i, j)
			if distance2(first.point(), second.point()) > collision*collision {
				b.collided[pair] = false
				continue
			}
			// A continuous contact cannot produce a second KO, even if a
			// pilot is pinned to the shore as recovery ends.
			if b.collided[pair] {
				continue
			}
			b.collided[pair] = true
			if b.recovering(first) || b.recovering(second) {
				continue
			}
			b.impact(i, j)
		}
	}
}

func (b *Battle) recovering(p *Pilot) bool {
	return p.SpinUntil > 0 && b.before(p.SpinUntil+recovery)
}

func (b *Battle) impact(i, j int) {
	s := &b.state
	a, z := &s.Pilots[i], &s.Pilots[j]
	hull := i == s.Carrier || j == s.Carrier
	if hull && !b.before(s.SafeUntil) {
		// At the back of the plane the ring and hull overlap. A clean
		// steal takes priority over bouncing off the carrier.
		thief := a
		if i == s.Carrier {
			thief = z
		}
		if distance2(thief.point(), s.Hook) <= b.rules.Reach*b.rules.Reach+1e-9 {
			return
		}
	}
	angle := math.Atan2(a.Y-z.Y, a.X-z.X)
	if a.X == z.X && a.Y == z.Y {
		angle = a.Heading + math.Pi/2
	}
	dy, dx := math.Sincos(angle)
	if i != s.Carrier {
		b.knock(i, dx, dy)
	}
	if j != s.Carrier {
		b.knock(j, -dx, -dy)
	}
	if hull || s.Carrier < 0 {
		return
	}
	team := b.teams[s.Carrier]
	if b.teams[i] == team && b.before(z.SpinUntil) {
		a.Interceptions++
		s.Scores[team].Interceptions++
	}
	if b.teams[j] == team && b.before(a.SpinUntil) {
		z.Interceptions++
		s.Scores[team].Interceptions++
	}
}

func (b *Battle) knock(i int, dx, dy float64) {
	p := &b.state.Pilots[i]
	if b.before(p.ShieldUntil) {
		p.ShieldUntil = 0
		return
	}
	p.Boosted = false
	p.SpinUntil = b.Time() + b.rules.Spin
	for range int(math.Ceil((b.state.HalfWidth + 1) / substep)) {
		x, y := p.X+dx*substep, p.Y+dy*substep
		if !b.land(Point{x, y}) {
			break
		}
		b.flights[i].advance(p, dx*substep, dy*substep)
	}
	p.Side = 0
}
