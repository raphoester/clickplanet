//go:build testing

package flags

import "slices"

func (b *Battle) Clone() *Battle {
	c := *b
	c.state = b.snapshot(true)
	c.flags = make([]*Objective, len(b.flags))
	c.flags[0] = &c.state.Objective
	for i := range c.state.Additional {
		c.flags[i+1] = &c.state.Additional[i]
	}
	c.best = slices.Clone(b.best)
	c.flights = slices.Clone(b.flights)
	c.nextDrop = slices.Clone(b.nextDrop)
	c.ready = slices.Clone(b.ready)
	c.order = slices.Clone(b.order)
	c.held = slices.Clone(b.held)
	c.collided = slices.Clone(b.collided)
	c.frozen = slices.Clone(b.frozen)
	return &c
}
