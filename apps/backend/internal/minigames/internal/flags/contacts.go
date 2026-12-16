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
			// A ghost breaks contact even when a wall keeps the planes together.
			if distance2(first.point(), second.point()) > collision*collision || b.recovering(first) || b.recovering(second) {
				b.collided[pair] = false
				continue
			}
			if b.carried(i) != nil && b.carried(j) != nil {
				b.collided[pair] = false
				continue
			}
			// A shield absorbs the whole uninterrupted solid contact.
			if b.collided[pair] {
				continue
			}
			b.collided[pair] = true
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
	hull, thief := b.carried(i), z
	if hull == nil {
		hull, thief = b.carried(j), a
	}
	if hull != nil && !b.before(hull.SafeUntil) {
		// At the back of the plane the ring and hull overlap. A clean
		// steal takes priority over bouncing off the carrier.
		if distance2(thief.point(), hull.Hook) <= b.rules.Reach*b.rules.Reach+1e-9 {
			return
		}
	}
	angle := math.Atan2(a.Y-z.Y, a.X-z.X)
	if a.X == z.X && a.Y == z.Y {
		angle = a.Heading + math.Pi/2
	}
	dy, dx := math.Sincos(angle)
	if hull == nil || hull.Carrier != i {
		b.knock(i, dx, dy)
	}
	if hull == nil || hull.Carrier != j {
		b.knock(j, -dx, -dy)
	}
	if hull == nil {
		b.credit(i, j)
		b.credit(j, i)
	}
}

func (b *Battle) credit(pilot, rival int) {
	team := b.teams[pilot]
	if b.before(b.state.Pilots[rival].SpinUntil) && b.defending(team) {
		b.state.Pilots[pilot].Interceptions++
		b.state.Scores[team].Interceptions++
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
	width := b.state.HalfWidth
	for _, flag := range b.state.Additional {
		width = max(width, flag.HalfWidth)
	}
	for range int(math.Ceil((width + 1) / substep)) {
		x, y := p.X+dx*substep, p.Y+dy*substep
		if !b.land(Point{x, y}) {
			break
		}
		b.flights[i].advance(p, dx*substep, dy*substep)
	}
	p.Side = 0
}
