package live

import (
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

const backlog = 90

type Event interface{ live() }

type Seat struct {
	Account minigame.AccountID
	Country minigame.Country
}

type Practice struct {
	Open     bool
	Seated   bool
	Seats    []Seat
	StartsAt *time.Time
}

type Pilot struct {
	Account minigame.AccountID
	Team    int
}

type MatchStarted struct {
	Match    minigame.MatchID
	Province minigame.Province
	Grid     planes.Grid
	Cells    []int32
	Teams    []minigame.Country
	Pilots   []Pilot
	Plane    int
	Rules    planes.Rules
	Owners   []uint8
	Forts    []planes.Fort
	Pads     []planes.Pad
	Time     float64
	Heard    uint32
	Watching bool
}

type MatchTick struct {
	Match    minigame.MatchID
	Time     float64
	Ack      uint32
	Planes   []planes.Plane
	Events   []planes.Event
	Watchers int
}

type MatchOver struct {
	Match   minigame.MatchID
	Ranking minigame.Ranking
}

// MatchCalledOff: the match stopped before its end, and counts for nothing.
type MatchCalledOff struct {
	Match minigame.MatchID
}

func (Practice) live()       {}
func (MatchStarted) live()   {}
func (MatchTick) live()      {}
func (MatchOver) live()      {}
func (MatchCalledOff) live() {}

type Hub struct {
	mu        sync.Mutex
	joined    int
	listeners map[minigame.AccountID]map[int]chan Event
	watchers  map[minigame.MatchID]map[int]chan *Frame
	watched   int
}

func NewHub() *Hub {
	return &Hub{
		listeners: map[minigame.AccountID]map[int]chan Event{},
		watchers:  map[minigame.MatchID]map[int]chan *Frame{},
	}
}

func (h *Hub) Listen(account minigame.AccountID) (<-chan Event, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.joined++
	l, events := h.joined, make(chan Event, backlog)
	if h.listeners[account] == nil {
		h.listeners[account] = map[int]chan Event{}
	}
	h.listeners[account][l] = events
	return events, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.drop(account, l)
	}
}

func (h *Hub) Tell(account minigame.AccountID, event Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for l, events := range h.listeners[account] {
		select {
		case events <- event:
		default:
			h.drop(account, l)
		}
	}
}

func (h *Hub) drop(account minigame.AccountID, l int) {
	events, ok := h.listeners[account][l]
	if !ok {
		return
	}
	delete(h.listeners[account], l)
	close(events)
	if len(h.listeners[account]) == 0 {
		delete(h.listeners, account)
	}
}
