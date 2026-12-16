//go:build testing

package planes

import (
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

func (b *Dogfight) Clone() *Dogfight {
	c := *b
	c.planes = make([]*Plane, len(b.planes))
	for k, p := range b.planes {
		copied := *p
		copied.PadReady = slices.Clone(p.PadReady)
		c.planes[k] = &copied
	}
	c.bullets = slices.Clone(b.bullets)
	c.bombs = slices.Clone(b.bombs)
	c.shells = slices.Clone(b.shells)
	c.forts = slices.Clone(b.forts)
	c.owner = slices.Clone(b.owner)
	c.held = slices.Clone(b.held)
	c.track = slices.Clone(b.track)
	c.lagOf = slices.Clone(b.lagOf)
	c.scratch = slices.Clone(b.scratch)
	c.frozen = cpcolls.NewSet[int]()
	b.frozen.ForEach(func(plane int) { c.frozen.Add(plane) })
	c.events = nil
	return &c
}
