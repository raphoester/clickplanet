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
	PerMatch int
	Total    int
	// PerAccount: past it, an account's newest watch ends its oldest one, so a page that reopens after a network change
	// is never refused by the watch its old connection still holds.
	PerAccount int
	// PerScope: the watches one address holds, an IPv4 address or an IPv6 /64; past it a new one is refused.
	PerScope int
}

// Watcher: who holds a watch, by account and by address scope.
type Watcher struct {
	Account minigame.AccountID
	Scope   string
}

// Frame is one event every watcher of a match hears: encoded once, by the first stream that sends it.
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

// Watching is one open watch: its frames until they close, then whether a newer watch of its account closed them.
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

// oldestOf lists the account's watches a new one ends: its oldest, past the cap with the new one counted.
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

// Show hands every watcher of a match the same frame. A watcher a whole backlog behind is dropped: its page opens the
// watch again and gets the match as it is.
func (h *Hub) Show(match minigame.MatchID, event Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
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

// EndWatch closes every watch of a match that ended: each stream sends what it holds, then closes.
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
