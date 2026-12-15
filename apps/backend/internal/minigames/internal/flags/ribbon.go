package flags

import "math"

const collision = 1.65

func ribbonWidth(streak int) float64 {
	return 0.95 + 0.65*(1-math.Exp(-float64(streak)/450))
}

func (b *Battle) extend() {
	s := &b.state
	s.Streak++
	s.Hook = b.hook(s.Carrier)
	s.HalfWidth = ribbonWidth(s.Streak)
	s.TrailCount = min(s.Streak, 6+s.Streak*36/100)
	b.trail = append(b.trail, s.Hook)
	b.trail = b.trail[len(b.trail)-s.TrailCount:]
	for i := range s.Pilots {
		p := &s.Pilots[i]
		p.Boosted = false
		if i != s.Carrier && !b.before(p.SpinUntil) {
			_, p.Boosted = b.ribbon(p.point())
		}
	}
}

// Use the whole segment between ticks so the ribbon has smooth edges.
// The segment's direction also gives a collision its two opposite sides.
func (b *Battle) ribbon(at Point) (Point, bool) {
	w := b.state.HalfWidth
	for k := len(b.trail) - 1; k > 0; k-- {
		a, z := b.trail[k-1], b.trail[k]
		if at.X < min(a.X, z.X)-w || at.X > max(a.X, z.X)+w || at.Y < min(a.Y, z.Y)-w || at.Y > max(a.Y, z.Y)+w {
			continue
		}
		dx, dy := z.X-a.X, z.Y-a.Y
		length2 := dx*dx + dy*dy
		if length2 == 0 {
			continue
		}
		t := max(0.0, min(1.0, ((at.X-a.X)*dx+(at.Y-a.Y)*dy)/length2))
		if distance2(at, Point{a.X + dx*t, a.Y + dy*t}) <= w*w {
			return Point{dx, dy}, true
		}
	}
	if distance2(at, b.state.Hook) <= w*w {
		h := b.state.Pilots[b.state.Carrier].Heading
		return Point{math.Cos(h), math.Sin(h)}, true
	}
	return Point{}, false
}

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
			// A shore can block a knock. Staying in contact through a
			// spin must never count as a second collision.
			if b.collided[pair] || !first.Boosted || !second.Boosted {
				continue
			}
			b.collided[pair] = true
			tangent, _ := b.ribbon(first.point())
			n := math.Hypot(tangent.X, tangent.Y)
			dx, dy := -tangent.Y/n, tangent.X/n
			if (first.X-second.X)*dx+(first.Y-second.Y)*dy < 0 {
				dx, dy = -dx, -dy
			}
			b.knock(i, dx, dy)
			b.knock(j, -dx, -dy)
		}
	}
}

func (b *Battle) knock(i int, dx, dy float64) {
	p := &b.state.Pilots[i]
	p.Boosted = false
	p.SpinUntil = b.Time() + b.rules.Spin
	if team := b.teams[i]; team == b.teams[b.state.Carrier] {
		p.Interceptions++
		b.state.Scores[team].Interceptions++
	}
	for range int(math.Ceil((b.state.HalfWidth + 1) / substep)) {
		x, y := p.X+dx*substep, p.Y+dy*substep
		if !b.land(Point{x, y}) {
			break
		}
		b.flights[i].advance(p, dx*substep, dy*substep)
	}
	b.flights[i].side = 0
}
