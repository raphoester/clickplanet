package live

import (
	"errors"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
)

var (
	ErrMatchFull  = errors.New("this match has as many watchers as it takes")
	ErrServerFull = errors.New("the server has as many watchers as it takes")
)

type Caps struct {
	PerMatch int
	Total    int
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

func (h *Hub) Watch(match minigame.MatchID, caps Caps) (<-chan *Frame, func(), error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.watchers[match]) >= caps.PerMatch {
		return nil, nil, ErrMatchFull
	}
	if h.watched >= caps.Total {
		return nil, nil, ErrServerFull
	}
	h.joined++
	l, frames := h.joined, make(chan *Frame, backlog)
	if h.watchers[match] == nil {
		h.watchers[match] = map[int]chan *Frame{}
	}
	h.watchers[match][l] = frames
	h.watched++
	return frames, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.unwatch(match, l)
	}, nil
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
	for l, frames := range h.watchers[match] {
		select {
		case frames <- frame:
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
	frames, ok := h.watchers[match][l]
	if !ok {
		return
	}
	delete(h.watchers[match], l)
	close(frames)
	h.watched--
	if len(h.watchers[match]) == 0 {
		delete(h.watchers, match)
	}
}
