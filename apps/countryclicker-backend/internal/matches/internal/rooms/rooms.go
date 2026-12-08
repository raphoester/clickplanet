// Package rooms holds the matches the process plays, in memory: a room each, its listeners, and the tick that moves
// them all. A deploy ends every room, and the pages open new ones.
package rooms

import (
	"context"
	"errors"
	"maps"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

var (
	ErrNoRoom = errors.New("no such match")
	ErrFull   = errors.New("the server holds as many matches as it can")
)

const (
	// The tick: the bots' clicks and the clocks move this often.
	tick = 100 * time.Millisecond
	// How long an ended room stays, for a page that reconnects to read its result.
	linger = 2 * time.Minute
	// A listener this many events behind is dropped: its page reconnects and reads the state again.
	backlog = 512
)

// Event is one change a listener hears: the whole state, a take, or the end.
type Event struct {
	State *match.Snapshot
	Take  *match.Take
	End   *Ending
}

type Ending struct {
	Result match.Result
	// The tiles each seat's own takes hold, by seat.
	Tiles []int
}

// Milestone is a step a guest reaches in a match, for the funnel.
type Milestone int

const (
	FirstClick Milestone = iota + 1
	TenClicks
	MatchStarted
	MatchFinished
)

// Milestones hears each guest's steps. It must not block: it is told under a room's lock.
type Milestones interface {
	Reached(guest string, milestone Milestone, id match.ID, at time.Time)
}

type Rooms struct {
	ground     *ground.Ground
	maxRooms   int
	now        func() time.Time
	milestones Milestones

	mu    sync.Mutex
	rooms map[match.ID]*room
}

type room struct {
	mu     sync.Mutex
	match  *match.Match
	random *rand.Rand
	// Each listener's events, by the number the room gave it.
	listeners map[int]chan Event
	joined    int
	endedAt   time.Time
	// Each guest's takes in this match, for its first and its tenth.
	takes map[string]int
}

func New(g *ground.Ground, maxRooms int, now func() time.Time, milestones Milestones) *Rooms {
	return &Rooms{ground: g, maxRooms: maxRooms, now: now, milestones: milestones, rooms: map[match.ID]*room{}}
}

// Open is a room for the player, or the room it already waits or plays in.
func (r *Rooms) Open(player match.Player, flag ground.Flag, in rules.Rules) (match.ID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for id, existing := range r.rooms {
		existing.mu.Lock()
		live := existing.match.Phase() != match.Ended && existing.match.SeatOf(player.Guest) >= 0
		existing.mu.Unlock()
		if live {
			return id, nil
		}
	}
	if len(r.rooms) >= r.maxRooms {
		return match.ID{}, ErrFull
	}

	id := match.ID(uuid.New())
	m, err := match.New(id, r.ground, in, player, flag, r.now())
	if err != nil {
		return match.ID{}, err //nolint:wrapcheck // the match names why.
	}
	r.rooms[id] = &room{
		match:     m,
		random:    rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), //nolint:gosec // bots, not secrets.
		listeners: map[int]chan Event{},
		takes:     map[string]int{},
	}
	return id, nil
}

func (r *Rooms) room(id match.ID) (*room, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	found, ok := r.rooms[id]
	if !ok {
		return nil, ErrNoRoom
	}
	return found, nil
}

// Click is the guest's take of tile, told to the room's listeners.
func (r *Rooms) Click(id match.ID, guest string, tile ground.Tile) (match.Take, error) {
	found, err := r.room(id)
	if err != nil {
		return match.Take{}, err
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	now := r.now()
	take, err := found.match.Click(guest, tile, now)
	if err != nil {
		return match.Take{}, err //nolint:wrapcheck // the match names why.
	}
	found.tell(Event{Take: &take})
	found.takes[guest]++
	switch found.takes[guest] {
	case 1:
		r.milestones.Reached(guest, FirstClick, id, now)
	case 10:
		r.milestones.Reached(guest, TenClicks, id, now)
	}
	return take, nil
}

// Subscription is a listener's view of a room: the state as it opened, then each change. Events closes when the room
// goes, or when the listener falls behind.
type Subscription struct {
	State match.Snapshot
	// How the match ended, for a listener that comes after the end.
	Ended  *Ending
	Events <-chan Event
	Close  func()
}

func (r *Rooms) Listen(id match.ID) (Subscription, error) {
	found, err := r.room(id)
	if err != nil {
		return Subscription{}, err
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	found.joined++
	l, events := found.joined, make(chan Event, backlog)
	found.listeners[l] = events
	var ended *Ending
	if found.match.Phase() == match.Ended {
		ending := found.ending()
		ended = &ending
	}
	return Subscription{
		State:  found.match.Snapshot(),
		Ended:  ended,
		Events: events,
		Close: func() {
			found.mu.Lock()
			defer found.mu.Unlock()
			found.drop(l)
		},
	}, nil
}

func (rm *room) tell(event Event) {
	for l, events := range rm.listeners {
		select {
		case events <- event:
		default:
			rm.drop(l)
		}
	}
}

func (rm *room) drop(l int) {
	events, ok := rm.listeners[l]
	if !ok {
		return
	}
	delete(rm.listeners, l)
	close(events)
}

// Runner moves every room each tick: countdowns, bots, ends, and the ended rooms' removal.
type Runner struct {
	rooms *Rooms
}

func (r *Rooms) Runner() Runner {
	return Runner{rooms: r}
}

func (Runner) Name() string {
	return "matches rooms"
}

func (r Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			r.rooms.closeAll()
			return
		case <-ticker.C:
			r.rooms.Tick()
		}
	}
}

// Tick moves every room to now.
func (r *Rooms) Tick() {
	now := r.now()
	r.mu.Lock()
	all := maps.Clone(r.rooms)
	r.mu.Unlock()

	for id, found := range all {
		if found.advance(now, r.milestones) {
			r.mu.Lock()
			delete(r.rooms, id)
			r.mu.Unlock()
		}
	}
}

// advance moves the room to now, and says whether it is done with.
func (rm *room) advance(now time.Time, milestones Milestones) bool {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if rm.match.Phase() == match.Ended {
		if now.Sub(rm.endedAt) < linger {
			return false
		}
		for l := range rm.listeners {
			rm.drop(l)
		}
		return true
	}

	moment := rm.match.Tick(now, rm.random)
	if moment.Started {
		snapshot := rm.match.Snapshot()
		rm.tell(Event{State: &snapshot})
		rm.reached(snapshot, milestones, MatchStarted, now)
	}
	for i := range moment.Takes {
		rm.tell(Event{Take: &moment.Takes[i]})
	}
	if moment.Ended {
		rm.endedAt = now
		snapshot := rm.match.Snapshot()
		rm.tell(Event{State: &snapshot})
		ending := rm.ending()
		rm.tell(Event{End: &ending})
		rm.reached(snapshot, milestones, MatchFinished, now)
	}
	return false
}

func (rm *room) reached(snapshot match.Snapshot, milestones Milestones, milestone Milestone, at time.Time) {
	for _, seat := range snapshot.Seats {
		if !seat.Bot {
			milestones.Reached(seat.Guest, milestone, snapshot.ID, at)
		}
	}
}

func (rm *room) ending() Ending {
	snapshot := rm.match.Snapshot()
	tiles := make([]int, len(snapshot.Seats))
	for i := range tiles {
		tiles[i] = rm.match.TilesOf(i)
	}
	return Ending{Result: rm.match.Result(), Tiles: tiles}
}

func (r *Rooms) closeAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, found := range r.rooms {
		found.mu.Lock()
		for l := range found.listeners {
			found.drop(l)
		}
		found.mu.Unlock()
		delete(r.rooms, id)
	}
}
