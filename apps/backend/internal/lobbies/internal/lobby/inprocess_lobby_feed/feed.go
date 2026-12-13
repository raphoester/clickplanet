package inprocess_lobby_feed

import (
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

// A listener this many facts behind is dropped: its page reconnects and reads the lobbies again.
const backlog = 256

// Feed tells every listener each lobby's facts, in the order they were kept. Copied from the minigames' live hub.
type Feed struct {
	mu        sync.Mutex
	joined    int
	listeners map[int]chan lobby.Fact
}

func New() *Feed {
	return &Feed{listeners: map[int]chan lobby.Fact{}}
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

func (f *Feed) Tell(facts ...lobby.Fact) {
	f.mu.Lock()
	defer f.mu.Unlock()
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
