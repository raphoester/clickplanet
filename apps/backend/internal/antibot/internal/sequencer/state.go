package sequencer

import (
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/detect"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/evidence"
)

var _ evidence.Section = (*Watchdog)(nil)

type savedCaller struct {
	Scope        string
	LastTile     uint32
	LastPosition detect.Point
	LastMove     detect.Point
	Seen         bool
	Steps        []savedStep
}

type savedStep struct {
	At         int64
	Size       int64
	BreaksLine bool
}

func (w *Watchdog) Save() ([]byte, error) {
	w.mu.Lock()

	saved := make([]savedCaller, 0, len(w.callers))
	for scope, c := range w.callers {
		steps := make([]savedStep, 0, len(c.steps))
		for _, s := range c.steps {
			steps = append(steps, savedStep{At: evidence.Nanos(s.at), Size: s.size, BreaksLine: s.breaksLine})
		}
		saved = append(saved, savedCaller{
			Scope: scope, LastTile: c.lastTile, LastPosition: c.lastPosition, LastMove: c.lastMove,
			Seen: c.seen, Steps: steps,
		})
	}

	w.mu.Unlock()

	return evidence.Encode(saved)
}

func (w *Watchdog) Load(data []byte) error {
	var saved []savedCaller
	if err := evidence.Decode(data, &saved); err != nil {
		return err
	}

	callers := make(map[string]*caller, len(saved))
	for _, c := range saved {
		loaded := &caller{lastTile: c.LastTile, lastPosition: c.LastPosition, lastMove: c.LastMove, seen: c.Seen}
		for _, s := range c.Steps {
			loaded.steps = append(loaded.steps, step{at: evidence.Time(s.At), size: s.Size, breaksLine: s.BreaksLine})
		}
		if kept := capacity(w.rules()); len(loaded.steps) > kept {
			loaded.steps = loaded.steps[len(loaded.steps)-kept:]
		}
		callers[c.Scope] = loaded
	}

	w.mu.Lock()
	w.callers = callers
	w.mu.Unlock()

	return nil
}

func (w *Watchdog) Forget(before time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()

	for scope, c := range w.callers {
		c.prune(before)
		if len(c.steps) == 0 {
			delete(w.callers, scope)
		}
	}
}
