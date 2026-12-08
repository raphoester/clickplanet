package arenas

import (
	"sync/atomic"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// InPlay is the arena open now, in memory: every play asks it whether the map is frozen.
type InPlay struct {
	open  atomic.Pointer[playing]
	clock cptime.Clock
}

type playing struct {
	opening  Opening
	finished bool
}

func NewInPlay(clock cptime.Clock) *InPlay {
	return &InPlay{clock: clock}
}

// Resume takes on the arena open at boot, if any, finished or not.
func (p *InPlay) Resume(arena Arena) {
	if arena.Opened && !arena.Closed {
		p.open.Store(&playing{opening: arena.Opening, finished: arena.Finished})
	}
}

func (p *InPlay) Open(opening Opening) {
	p.open.Store(&playing{opening: opening})
}

// Finish freezes the arena open when it is this one: its game is over.
func (p *InPlay) Finish(id ID) {
	p.change(id, func(open playing) playing {
		open.finished = true
		return open
	})
}

// Move ends the arena open sooner when it is this one; a finished one stays frozen.
func (p *InPlay) Move(moving Moving) {
	p.change(moving.ID, func(open playing) playing {
		open.opening.EndsAt = moving.EndsAt
		return open
	})
}

func (p *InPlay) change(id ID, change func(playing) playing) {
	for {
		open := p.open.Load()
		if open == nil || open.opening.ID != id {
			return
		}
		changed := change(*open)
		if p.open.CompareAndSwap(open, &changed) {
			return
		}
	}
}

// Close forgets the arena open when it is this one.
func (p *InPlay) Close(id ID) {
	if open := p.open.Load(); open != nil && open.opening.ID == id {
		p.open.CompareAndSwap(open, nil)
	}
}

// Freeze is the arena's freeze, as long as its opening says, and from its finish on.
func (p *InPlay) Freeze() clicks.Freeze {
	open := p.open.Load()
	return clicks.Freeze(open != nil && (open.finished || open.opening.Freezes(p.clock.Now())))
}
