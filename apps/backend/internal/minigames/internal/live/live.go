package live

import (
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
)

const backlog = 90

type Event interface{ live() }

type Seat struct {
	Account minigame.AccountID
	Country minigame.Country
}

type Practice struct {
	Kind     records.Kind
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

type LoopStarted struct {
	Match    minigame.MatchID
	Province minigame.Province
	Grid     planes.Grid
	Cells    []int32
	Teams    []minigame.Country
	Pilots   []Pilot
	Pilot    int
	Rules    loops.Rules
	Owners   []uint8
	Homes    []loops.Home
	Trails   [][]int
	Time     float64
	Heard    uint32
	Watching bool
}

type LoopTick struct {
	Match    minigame.MatchID
	Time     float64
	Ack      uint32
	Pilots   []loops.Pilot
	Laid     [][]int
	Events   []loops.Event
	Watchers int
}

type FlagStarted struct {
	Match    minigame.MatchID
	Province minigame.Province
	Grid     planes.Grid
	Cells    []int32
	Teams    []minigame.Country
	Pilots   []Pilot
	Pilot    int
	Rules    flags.Rules
	State    flags.State
	Time     float64
	Heard    uint32
	Watching bool
}

type FlagTick struct {
	Match    minigame.MatchID
	Time     float64
	Ack      uint32
	State    flags.State
	Watchers int
}

type MatchOver struct {
	Match      minigame.MatchID
	Ranking    minigame.Ranking
	FlagTrails map[minigame.Country][]flags.Point
}

type MatchCalledOff struct {
	Match minigame.MatchID
}

func (Practice) live()       {}
func (MatchStarted) live()   {}
func (MatchTick) live()      {}
func (LoopStarted) live()    {}
func (LoopTick) live()       {}
func (FlagStarted) live()    {}
func (FlagTick) live()       {}
func (MatchOver) live()      {}
func (MatchCalledOff) live() {}

type Hub struct {
	mu        sync.Mutex
	joined    int
	listeners map[minigame.AccountID]map[int]chan Event
	watchers  map[minigame.MatchID]map[int]*watch
	watched   int
}

func NewHub() *Hub {
	return &Hub{
		listeners: map[minigame.AccountID]map[int]chan Event{},
		watchers:  map[minigame.MatchID]map[int]*watch{},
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

type Told struct {
	Account minigame.AccountID
	Event   Event
}

func (h *Hub) Fan(match minigame.MatchID, shown Event, told []Told) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.show(match, shown)
	for _, t := range told {
		h.tell(t.Account, t.Event)
	}
}

func (h *Hub) Tell(account minigame.AccountID, event Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.tell(account, event)
}

func (h *Hub) tell(account minigame.AccountID, event Event) {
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

// A listener subscribes before it reads the match. A tick queued in that gap
// is already in the opening trail, so appending its hook would duplicate it.
type FlagSnapshot struct {
	match  minigame.MatchID
	at     float64
	active bool
}

func (e FlagStarted) Snapshot() FlagSnapshot {
	return FlagSnapshot{match: e.Match, at: e.Time, active: true}
}

func (s FlagSnapshot) Includes(event Event) bool {
	if !s.active {
		return false
	}
	switch e := event.(type) {
	case FlagStarted:
		return s.match == e.Match && e.Time <= s.at
	case FlagTick:
		return s.match == e.Match && e.Time <= s.at
	}
	return false
}
