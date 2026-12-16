package flags

import "math"

const (
	shieldGrace  = 0.6
	gustDuration = 1.2
)

// A fresh possession gets a nearby escape route unless a lightning
// pickup is already in play. Everyone can contest it until expiry.
func (b *Battle) updateGust(index int) {
	s := b.flags[index]
	switch {
	case s.Gust != nil:
		if !b.collect(*s.Gust, GustPickup) && b.ticks < b.nextDrop[index] {
			return
		}
		s.Gust = nil
		b.nextDrop[index] = b.ticks + 105 + b.drops.IntN(75)
	case s.Streak == 1:
		b.nextDrop[index] = b.ticks + 9 + b.drops.IntN(18)
	case b.ticks >= b.nextDrop[index]:
		s.Gust = b.placeGust(&b.state.Pilots[s.Carrier])
		b.nextDrop[index] = b.ticks + 78
		if s.Gust == nil {
			b.nextDrop[index] = b.ticks + 15
		}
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
		if d > length+4 && b.land(drop) && clearOf(drop, b.state.Shields, 6) && b.clearOfGusts(drop) {
			return &drop
		}
	}
	return nil
}

func (b *Battle) clearOfGusts(at Point) bool {
	for _, flag := range b.flags {
		if flag.Gust != nil && distance2(*flag.Gust, at) < 36 {
			return false
		}
	}
	return true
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
	if s.Volley != nil && b.collect(*s.Volley, FirePickup) {
		s.Volley = nil
	}
	remaining := s.Shields[:0]
	for _, drop := range s.Shields {
		if !b.collect(drop, ShieldPickup) {
			remaining = append(remaining, drop)
		}
	}
	s.Shields = remaining
}

func (b *Battle) placeSupplies() {
	s := &b.state
	// All aircraft share one wave. Rotate through the active pursuits,
	// including when the first hook is still on the ground.
	var carrier *Pilot
	for range b.flags {
		flag := b.flags[b.waveFlag]
		b.waveFlag = (b.waveFlag + 1) % len(b.flags)
		if flag.Carrier >= 0 {
			carrier = &s.Pilots[flag.Carrier]
			break
		}
	}
	if carrier == nil {
		return
	}
	s.Shields, s.Volley = s.Shields[:0], nil
	side := 1.0
	if b.supply.IntN(2) == 0 {
		side = -1
	}
	for _, sign := range [...]float64{side, -side} {
		drop, ok := b.flank(carrier, sign)
		if !ok {
			continue
		}
		if b.offerFire && s.Volley == nil {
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

type slot struct {
	charges  *uint32
	limit    uint32
	until    *float64
	duration float64
}

func (p *Pilot) slot(kind PickupKind) slot {
	switch kind {
	case GustPickup:
		return slot{&p.GustCharges, 2, &p.GustUntil, gustDuration}
	case ShieldPickup:
		return slot{&p.ShieldCharges, 5, &p.ShieldUntil, shieldDuration}
	case FirePickup:
		return slot{&p.FireCharges, 3, &p.FireUntil, fireDuration}
	default:
		return slot{}
	}
}

func (b *Battle) collect(drop Point, kind PickupKind) bool {
	s := &b.state
	closest, best := -1, math.Inf(1)
	for _, i := range b.order {
		p := &s.Pilots[i]
		slot := p.slot(kind)
		if b.before(p.SpinUntil) || slot.charges == nil || *slot.charges >= slot.limit {
			continue
		}
		d := distance2(p.point(), drop)
		if d <= supplyRadius*supplyRadius && d < best-1e-9 {
			closest, best = i, d
		}
	}
	if closest < 0 {
		return false
	}
	p := &s.Pilots[closest]
	*p.slot(kind).charges++
	p.PickupTick, p.PickupKind = b.ticks, kind
	return true
}

// Place pickups beside the chase. Avoid spawning a bonus directly under a
// plane, on the ribbon, in the sea, or on top of a lightning pickup.
func (b *Battle) flank(p *Pilot, side float64) (Point, bool) {
	s := &b.state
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
		if !b.clearOfGusts(q) {
			continue
		}
		free := true
		for i := range s.Pilots {
			if distance2(s.Pilots[i].point(), q) < 16 {
				free = false
				break
			}
		}
		for _, flag := range b.flags {
			if distance2(q, flag.Hook) < 36 || !clearOf(q, flag.Trail, 6) {
				free = false
				break
			}
		}
		if free {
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
