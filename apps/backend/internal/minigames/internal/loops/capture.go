package loops

import "slices"

func (b *Battle) capture(p *Pilot) {
	team := p.Team + 1
	f := b.field
	seen := b.seen
	clear(seen)
	queue := b.queue
	head, tail := 0, 0
	for c := range seen {
		if f.Edge[c] && !b.walls(c, p.Team) {
			seen[c] = true
			queue[tail] = c
			tail++
		}
	}
	for head < tail {
		c := queue[head]
		head++
		for k := f.First[c]; k < f.First[c+1]; k++ {
			n := int(f.Neighbours[k])
			if seen[n] || b.walls(n, p.Team) {
				continue
			}
			seen[n] = true
			queue[tail] = n
			tail++
		}
	}
	var taken []int
	for c := range seen {
		if seen[c] || int(b.owner[c]) == team || b.teammateTrail(c, p) {
			continue
		}
		taken = append(taken, c)
	}
	for _, c := range p.Trail {
		b.trailOf[c] = 0
	}
	p.Trail = p.Trail[:0]
	p.laid = 0
	stolen := 0
	for _, c := range taken {
		if b.owner[c] != 0 {
			stolen++
		}
		b.setOwner(c, team, p.ID+1)
	}
	b.events = append(b.events, Capture{Pilot: p.ID, Team: p.Team, X: p.X, Y: p.Y, At: b.time, Tiles: taken, Stolen: stolen})
	clear(seen)
	for _, c := range taken {
		seen[c] = true
	}
	for _, q := range b.pilots {
		if q.Team == p.Team || !q.Alive || len(q.Trail) == 0 {
			continue
		}
		if seen[q.Tile] || slices.ContainsFunc(q.Trail, func(c int) bool { return seen[c] }) {
			b.cut(q, p)
		}
	}
}

func (b *Battle) walls(tile, team int) bool {
	if int(b.owner[tile]) == team+1 {
		return true
	}
	trail := int(b.trailOf[tile])
	return trail != 0 && b.pilots[trail-1].Team == team
}

func (b *Battle) teammateTrail(tile int, p *Pilot) bool {
	trail := int(b.trailOf[tile])
	return trail != 0 && trail != p.ID+1 && b.pilots[trail-1].Team == p.Team
}
