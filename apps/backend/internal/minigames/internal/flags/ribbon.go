package flags

import "math"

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
			p.Boosted = b.ribbon(p.point())
		}
	}
}

// Use the whole segment between ticks so the ribbon has smooth edges.
func (b *Battle) ribbon(at Point) bool {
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
			return true
		}
	}
	return distance2(at, b.state.Hook) <= w*w
}
