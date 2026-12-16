package flags

import "math"

// Match Dogfight's forward auto-fire, spaced out because one hit is a
// full knockout. Commands remain steering only.
func (b *Battle) launchShots() {
	s := &b.state
	for i, p := range s.Pilots {
		if i == s.Carrier || !b.before(p.FireUntil) || b.before(p.SpinUntil) || b.ticks < b.ready[i] {
			continue
		}
		best, heading := 10.7, 0.0
		for j, q := range s.Pilots {
			if !b.rival(i, j) {
				continue
			}
			dx, dy := q.X-p.X, q.Y-p.Y
			d, angle := math.Hypot(dx, dy), math.Atan2(dy, dx)
			if d < best && math.Abs(wrap(angle-p.Heading)) <= 0.42 {
				heading, best = angle, d
			}
		}
		if best < 10.7 {
			b.ready[i] = b.ticks + 12
			s.Shots = append(s.Shots, Shot{
				X: p.X + 1.2*math.Cos(p.Heading), Y: p.Y + 1.2*math.Sin(p.Heading),
				Heading: heading, Owner: i, Until: b.Time() + 0.32,
			})
		}
	}
}

// Recheck eligibility on impact. The pilot in front may now hold the flag.
func (b *Battle) rival(owner, i int) bool {
	return i != b.state.Carrier && b.teams[i] != b.teams[owner] && !b.recovering(&b.state.Pilots[i])
}

func (b *Battle) advanceShots() {
	s := &b.state
	live := s.Shots[:0]
	for _, shot := range s.Shots {
		if !b.before(shot.Until) || shot.Owner == s.Carrier {
			continue
		}
		dy, dx := math.Sincos(shot.Heading)
		shot.X += dx * 41 * Tick
		shot.Y += dy * 41 * Tick
		hit := -1
		for i := range s.Pilots {
			if b.rival(shot.Owner, i) && distance2(Point{shot.X, shot.Y}, s.Pilots[i].point()) <= 1.1*1.1 {
				hit = i
				break
			}
		}
		if hit < 0 {
			live = append(live, shot)
			continue
		}
		b.knock(hit, dx, dy)
		if team := b.teams[shot.Owner]; team == b.teams[s.Carrier] && b.before(s.Pilots[hit].SpinUntil) {
			s.Pilots[shot.Owner].Interceptions++
			s.Scores[team].Interceptions++
		}
	}
	s.Shots = live
}
