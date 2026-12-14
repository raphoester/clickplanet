package inprocess_clash_feed

import (
	"maps"
	"slices"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

// A listener this many facts behind is dropped: its page reconnects and reads the clashes again.
const backlog = 256

// A clash waiting on this many later versions stops waiting for the missing one: the page reads the clash again.
const mostAhead = 16

// Feed tells every listener each clash's facts in the order of its versions. Copied from the minigames' live hub.
type Feed struct {
	mu        sync.Mutex
	joined    int
	listeners map[int]chan clash.Fact
	order     map[clash.ID]*queue
}

type queue struct {
	next    uint64
	pending map[uint64][]clash.Fact
}

func New() *Feed {
	return &Feed{listeners: map[int]chan clash.Fact{}, order: map[clash.ID]*queue{}}
}

func (f *Feed) Listen() (<-chan clash.Fact, func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.joined++
	l, facts := f.joined, make(chan clash.Fact, backlog)
	f.listeners[l] = facts
	return facts, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.drop(l)
	}
}

// Tell takes one transaction's facts: an early version waits for the one before, an old one is dropped.
func (f *Feed) Tell(facts ...clash.Fact) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var clashes []clash.ID
	for _, fact := range facts {
		stamp := fact.Stamp()
		q, ok := f.order[stamp.Clash]
		if !ok {
			q = &queue{next: stamp.Version, pending: map[uint64][]clash.Fact{}}
			f.order[stamp.Clash] = q
		}
		if stamp.Version < q.next {
			continue
		}
		q.pending[stamp.Version] = append(q.pending[stamp.Version], fact)
		if !slices.Contains(clashes, stamp.Clash) {
			clashes = append(clashes, stamp.Clash)
		}
	}
	for _, id := range clashes {
		f.flush(id)
	}
}

func (f *Feed) flush(id clash.ID) {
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
		if slices.ContainsFunc(facts, clash.Ends) {
			delete(f.order, id)
			return
		}
	}
}

func (f *Feed) send(facts []clash.Fact) {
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
