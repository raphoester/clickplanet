package flags

import "math"

func ribbonWidth(streak int) float64 {
	return 0.95 + 0.65*(1-math.Exp(-float64(streak)/450))
}

// Contacts need this tick's hook and width. Commit the trail only after
// steals, so a change of carrier can still save the previous scored trail.
func (o *Objective) move(hook Point) {
	o.Hook = hook
	o.HalfWidth = ribbonWidth(o.Streak + 1)
}

func (o *Objective) extend() {
	o.Streak++
	o.TrailCount = min(o.Streak, 6+o.Streak*36/100)
	o.Trail = append(o.Trail, o.Hook)
	o.Trail = o.Trail[len(o.Trail)-o.TrailCount:]
}

func (b *Battle) boost() {
	for i := range b.state.Pilots {
		p := &b.state.Pilots[i]
		p.Boosted = false
		if b.carried(i) != nil || b.before(p.SpinUntil) {
			continue
		}
		for _, flag := range b.flags {
			if flag.Carrier >= 0 && flag.ribbon(p.point()) {
				p.Boosted = true
				break
			}
		}
	}
}

// Use the whole segment between ticks so the ribbon has smooth edges.
func (o *Objective) ribbon(at Point) bool {
	w := o.HalfWidth
	for k := len(o.Trail) - 1; k > 0; k-- {
		a, z := o.Trail[k-1], o.Trail[k]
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
	return distance2(at, o.Hook) <= w*w
}
