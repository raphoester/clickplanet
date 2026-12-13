package inprocess_lobby_feed

import (
	"maps"
	"slices"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

// A listener this many facts behind is dropped: its page reconnects and reads the lobbies again.
const backlog = 256

// A lobby waiting on this many later versions stops waiting for the missing one: the page reads the lobby again.
const mostAhead = 16

// Feed tells every listener each lobby's facts in the order of its versions. Copied from the minigames' live hub.
type Feed struct {
	mu        sync.Mutex
	joined    int
	listeners map[int]chan lobby.Fact
	order     map[lobby.ID]*queue
}

type queue struct {
	next    uint64
	pending map[uint64][]lobby.Fact
}

func New() *Feed {
	return &Feed{listeners: map[int]chan lobby.Fact{}, order: map[lobby.ID]*queue{}}
}

func (f *Feed) Listen() (<-chan lobby.Fact, func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.joined++
	l, facts := f.joined, make(chan lobby.Fact, backlog)
	f.listeners[l] = facts
	return facts, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.drop(l)
	}
}

// Tell takes one transaction's facts: an early version waits for the one before, an old one is dropped.
func (f *Feed) Tell(facts ...lobby.Fact) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var lobbies []lobby.ID
	for _, fact := range facts {
		stamp := fact.Stamp()
		q, ok := f.order[stamp.Lobby]
		if !ok {
			q = &queue{next: stamp.Version, pending: map[uint64][]lobby.Fact{}}
			f.order[stamp.Lobby] = q
		}
		if stamp.Version < q.next {
			continue
		}
		q.pending[stamp.Version] = append(q.pending[stamp.Version], fact)
		if !slices.Contains(lobbies, stamp.Lobby) {
			lobbies = append(lobbies, stamp.Lobby)
		}
	}
	for _, id := range lobbies {
		f.flush(id)
	}
}

func (f *Feed) flush(id lobby.ID) {
	q := f.order[id]
	if len(q.pending) > mostAhead {
		q.next = slices.Min(slices.Collect(maps.Keys(q.pending)))
	}
	for {
		facts, ok := q.pending[q.next]
		if !ok {
			return
		}
		delete(q.pending, q.next)
		q.next++
		f.send(facts)
		if slices.ContainsFunc(facts, lobby.Ends) {
			delete(f.order, id)
			return
		}
	}
}

func (f *Feed) send(facts []lobby.Fact) {
	for l, listener := range f.listeners {
		for _, fact := range facts {
			select {
			case listener <- fact:
			default:
				f.drop(l)
			}
			if _, ok := f.listeners[l]; !ok {
				break
			}
		}
	}
}

func (f *Feed) drop(l int) {
	facts, ok := f.listeners[l]
	if !ok {
		return
	}
	delete(f.listeners, l)
	close(facts)
}
