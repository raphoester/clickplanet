package live

import (
	"cmp"
	"errors"
	"slices"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
)

var (
	ErrMatchFull   = errors.New("this match has as many watchers as it takes")
	ErrServerFull  = errors.New("the server has as many watchers as it takes")
	ErrAddressFull = errors.New("this address holds as many watches as it takes")
	ErrReplaced    = errors.New("this account opened a newer watch")
)

type Caps struct {
	PerMatch   int
	Total      int
	PerAccount int
	PerScope   int
}

type Watcher struct {
	Account minigame.AccountID
	Scope   string
}

type Frame struct {
	Event Event

	once    sync.Once
	encoded any
}

func (f *Frame) Encoded(encode func(Event) any) any {
	f.once.Do(func() { f.encoded = encode(f.Event) })
	return f.encoded
}

type watch struct {
	frames   chan *Frame
	watcher  Watcher
	replaced bool
}

type Watching struct {
	Frames <-chan *Frame

	hub   *Hub
	match minigame.MatchID
	l     int
	held  *watch
}

func (w *Watching) Stop() {
	w.hub.mu.Lock()
	defer w.hub.mu.Unlock()
	w.hub.unwatch(w.match, w.l)
}

func (w *Watching) Replaced() bool {
	w.hub.mu.Lock()
	defer w.hub.mu.Unlock()
	return w.held.replaced
}

type held struct {
	match minigame.MatchID
	l     int
	watch *watch
}

func (h *Hub) Watch(match minigame.MatchID, watcher Watcher, caps Caps) (*Watching, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ending := h.oldestOf(watcher.Account, caps.PerAccount)
	inMatch, inScope := len(h.watchers[match]), h.inScope(watcher.Scope)
	for _, old := range ending {
		if old.match == match {
			inMatch--
		}
		if old.watch.watcher.Scope == watcher.Scope {
			inScope--
		}
	}
	switch {
	case inMatch >= caps.PerMatch:
		return nil, ErrMatchFull
	case h.watched-len(ending) >= caps.Total:
		return nil, ErrServerFull
	case inScope >= caps.PerScope:
		return nil, ErrAddressFull
	}
	for _, old := range ending {
		old.watch.replaced = true
		h.unwatch(old.match, old.l)
	}
	h.joined++
	l, frames := h.joined, make(chan *Frame, backlog)
	if h.watchers[match] == nil {
		h.watchers[match] = map[int]*watch{}
	}
	added := &watch{frames: frames, watcher: watcher}
	h.watchers[match][l] = added
	h.watched++
	return &Watching{Frames: frames, hub: h, match: match, l: l, held: added}, nil
}

func (h *Hub) oldestOf(account minigame.AccountID, most int) []held {
	var mine []held
	for match, watches := range h.watchers {
		for l, w := range watches {
			if w.watcher.Account == account {
				mine = append(mine, held{match: match, l: l, watch: w})
			}
		}
	}
	slices.SortFunc(mine, func(a, b held) int { return cmp.Compare(a.l, b.l) })
	return mine[:min(max(len(mine)-most+1, 0), len(mine))]
}

func (h *Hub) inScope(scope string) int {
	n := 0
	for _, watches := range h.watchers {
		for _, w := range watches {
			if w.watcher.Scope == scope {
				n++
			}
		}
	}
	return n
}

func (h *Hub) Watchers(match minigame.MatchID) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.watchers[match])
}

func (h *Hub) Show(match minigame.MatchID, event Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.show(match, event)
}

func (h *Hub) show(match minigame.MatchID, event Event) {
	if len(h.watchers[match]) == 0 {
		return
	}
	frame := &Frame{Event: event}
	for l, w := range h.watchers[match] {
		select {
		case w.frames <- frame:
		default:
			h.unwatch(match, l)
		}
	}
}

func (h *Hub) EndWatch(match minigame.MatchID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for l := range h.watchers[match] {
		h.unwatch(match, l)
	}
}

func (h *Hub) unwatch(match minigame.MatchID, l int) {
	w, ok := h.watchers[match][l]
	if !ok {
		return
	}
	delete(h.watchers[match], l)
	close(w.frames)
	h.watched--
	if len(h.watchers[match]) == 0 {
		delete(h.watchers, match)
	}
}
