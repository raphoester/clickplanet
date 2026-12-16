//go:build testing

package loops

import "slices"

func (b *Battle) Clone() *Battle {
	c := *b
	c.pilots = make([]*Pilot, len(b.pilots))
	for k, p := range b.pilots {
		copied := *p
		copied.Trail = slices.Clone(p.Trail)
		c.pilots[k] = &copied
	}
	c.homes = slices.Clone(b.homes)
	c.owner = slices.Clone(b.owner)
	c.takenBy = slices.Clone(b.takenBy)
	c.trailOf = slices.Clone(b.trailOf)
	c.held = slices.Clone(b.held)
	c.seen = slices.Clone(b.seen)
	c.queue = slices.Clone(b.queue)
	c.frozen = slices.Clone(b.frozen)
	c.events = nil
	return &c
}
