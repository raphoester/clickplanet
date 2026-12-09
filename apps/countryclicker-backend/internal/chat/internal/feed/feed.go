// Package feed hands each room's new messages and removals to its listeners. It keeps nothing: a listener too slow is dropped, and
// its page reads the history again.
package feed

import (
	"sync"

	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
)

// A listener this many updates behind is dropped.
const backlog = 64

type Feed struct {
	mu        sync.Mutex
	next      int
	listeners map[message.Room]map[int]chan Update
}

func New() *Feed {
	return &Feed{listeners: map[message.Room]map[int]chan Update{}}
}

// Listen is room's updates from now on, until stop or until the listener falls behind: then the channel closes.
func (f *Feed) Listen(room message.Room) (<-chan Update, func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	id, updates := f.next, make(chan Update, backlog)
	if f.listeners[room] == nil {
		f.listeners[room] = map[int]chan Update{}
	}
	f.listeners[room][id] = updates
	return updates, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.drop(room, id)
	}
}

func (f *Feed) Publish(update Update) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, updates := range f.listeners[update.room] {
		select {
		case updates <- update:
		default:
			f.drop(update.room, id)
		}
	}
}

func (f *Feed) drop(room message.Room, id int) {
	updates, ok := f.listeners[room][id]
	if !ok {
		return
	}
	close(updates)
	delete(f.listeners[room], id)
	if len(f.listeners[room]) == 0 {
		delete(f.listeners, room)
	}
}
