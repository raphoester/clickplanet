package flags

import "math"

const (
	gustRadius   = 2.1
	gustDuration = 1.2
)

// Each possession gets its own chance to break away. Pickups, deadlines
// and boosts belong to this flight only. Mirrored by the local drops.ts.
func (b *Battle) updateGust() {
	s := &b.state
	p := &s.Pilots[s.Carrier]
	switch {
	case s.Streak == 1:
		s.Gust, s.GustUntil = nil, 0
		b.nextDrop = b.ticks + 9 + b.drops.IntN(18)
	case s.Gust != nil:
		if distance2(p.point(), *s.Gust) <= gustRadius*gustRadius {
			s.GustUntil = b.Time() + gustDuration
		} else if b.ticks < b.nextDrop {
			return
		}
		s.Gust = nil
		b.nextDrop = b.ticks + 105 + b.drops.IntN(75)
	case b.ticks >= b.nextDrop:
		s.Gust = b.placeGust(p)
		b.nextDrop = b.ticks + 78
		if s.Gust == nil {
			b.nextDrop = b.ticks + 15
		}
	}
	if !b.before(s.GustUntil) {
		s.GustUntil = 0
	}
}

// Try both sides of the nose, then a straight or a wider exit. Keep room
// to turn after collecting it. The next attempt can wait if we're boxed in.
func (b *Battle) placeGust(p *Pilot) *Point {
	bend := 0.22 + b.drops.Float64()*0.55
	if b.drops.IntN(2) == 0 {
		bend = -bend
	}
	length := 12 + b.drops.Float64()*4
	side := math.Copysign(1.15, bend)
	for _, turn := range [...]float64{bend, -bend, 0, side, -side} {
		dy, dx := math.Sincos(p.Heading + turn)
		at := func(d float64) Point { return Point{p.X + d*dx, p.Y + d*dy} }
		d := 1.0
		for d <= length+4 && b.land(at(d)) {
			d++
		}
		drop := at(length)
		if b.state.Volley != nil && distance2(drop, *b.state.Volley) < 36 {
			continue
		}
		if d > length+4 && b.land(drop) && clearOf(drop, b.state.Shields, 6) {
			return &drop
		}
	}
	return nil
}

const (
	supplyRadius   = 2.1
	shieldDuration = 6
	fireDuration   = 5
)

// Leave these pickups in place through a steal. A detour should not be
// wasted just because somebody else got to the hook first.
func (b *Battle) updateSupplies() {
	s := &b.state
	if b.nextWave == 0 {
		b.nextWave = b.ticks + 18
	}
	if b.ticks >= b.nextWave {
		b.placeSupplies()
	}
	if s.Volley != nil {
		if i := b.collector(*s.Volley); i >= 0 {
			s.Pilots[i].FireUntil = b.Time() + fireDuration
			s.Volley = nil
		}
	}
	remaining := s.Shields[:0]
	for _, drop := range s.Shields {
		if i := b.collector(drop); i >= 0 {
			s.Pilots[i].ShieldUntil = b.Time() + shieldDuration
		} else {
			remaining = append(remaining, drop)
		}
	}
	s.Shields = remaining
}

func (b *Battle) placeSupplies() {
	s := &b.state
	s.Shields, s.Volley = s.Shields[:0], nil
	side := 1.0
	if b.supply.IntN(2) == 0 {
		side = -1
	}
	for _, sign := range [...]float64{side, -side} {
		drop, ok := b.flank(sign)
		if !ok {
			continue
		}
		// In a duel the only other pilot carries the flag and is immune.
		if b.offerFire && len(s.Pilots) > 2 && s.Volley == nil {
			s.Volley = &drop
		} else {
			s.Shields = append(s.Shields, drop)
		}
		if len(s.Pilots) < 6 {
			break
		}
	}
	b.nextWave = b.ticks + 18
	if len(s.Shields) > 0 || s.Volley != nil {
		b.offerFire = !b.offerFire
		b.nextWave = b.ticks + 78 + b.supply.IntN(48)
	}
}

func (b *Battle) collector(drop Point) int {
	s := &b.state
	closest, best := -1, math.Inf(1)
	for _, i := range b.order {
		p := &s.Pilots[i]
		if i == s.Carrier || b.before(p.SpinUntil) || b.before(p.ShieldUntil) || b.before(p.FireUntil) {
			continue
		}
		d := distance2(p.point(), drop)
		if d <= supplyRadius*supplyRadius && d < best-1e-9 {
			closest, best = i, d
		}
	}
	return closest
}

// Place pickups beside the chase. Avoid spawning a bonus directly under a
// plane, on the ribbon, in the sea, or on top of a lightning pickup.
func (b *Battle) flank(side float64) (Point, bool) {
	s := &b.state
	p := s.Pilots[s.Carrier]
	dy, dx := math.Sincos(p.Heading)
	for k := range 10 {
		along := b.supply.Float64()
		if k < 5 {
			along = -5 + along*12
		} else {
			along *= -12
		}
		across := side * (8 + b.supply.Float64()*6)
		q := Point{p.X + dx*along - dy*across, p.Y + dy*along + dx*across}
		tile := b.field.TileAt(q.X, q.Y)
		if tile < 0 || !b.field.Piece[tile] || b.field.Depth[tile] < 2 {
			continue
		}
		if s.Gust != nil && distance2(*s.Gust, q) < 36 {
			continue
		}
		free := true
		for i := range s.Pilots {
			if distance2(s.Pilots[i].point(), q) < 16 {
				free = false
				break
			}
		}
		if free && clearOf(q, b.trail, 6) {
			return q, true
		}
	}
	return Point{}, false
}

func clearOf(p Point, points []Point, gap float64) bool {
	for _, q := range points {
		if distance2(p, q) < gap*gap {
			return false
		}
	}
	return true
}
