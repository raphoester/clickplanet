// Package feed hands each room's new messages to its listeners. It keeps nothing: a listener too slow is dropped, and
// its page reads the history again.
package feed

import (
	"sync"

	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
)

// A listener this many messages behind is dropped.
const backlog = 64

type Feed struct {
	mu        sync.Mutex
	next      int
	listeners map[message.Room]map[int]chan message.Snapshot
}

func New() *Feed {
	return &Feed{listeners: map[message.Room]map[int]chan message.Snapshot{}}
}

// Listen is room's messages from now on, until stop or until the listener falls behind: then the channel closes.
func (f *Feed) Listen(room message.Room) (<-chan message.Snapshot, func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	id, messages := f.next, make(chan message.Snapshot, backlog)
	if f.listeners[room] == nil {
		f.listeners[room] = map[int]chan message.Snapshot{}
	}
	f.listeners[room][id] = messages
	return messages, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.drop(room, id)
	}
}

func (f *Feed) Publish(m message.Snapshot) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, messages := range f.listeners[m.Room] {
		select {
		case messages <- m:
		default:
			f.drop(m.Room, id)
		}
	}
}

func (f *Feed) drop(room message.Room, id int) {
	messages, ok := f.listeners[room][id]
	if !ok {
		return
	}
	close(messages)
	delete(f.listeners[room], id)
	if len(f.listeners[room]) == 0 {
		delete(f.listeners, room)
	}
}
