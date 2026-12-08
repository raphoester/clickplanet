// Package rooms holds the matches the process plays, in memory: a room each, its listeners, and the tick that moves
// them all. The store keeps them every few seconds and once more at a stop, and the next boot resumes them.
package rooms

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpcolls"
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
	// The store keeps every room this often, and once more when the process stops.
	keepEvery   = 2 * time.Second
	keepTimeout = 10 * time.Second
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

// Milestones hears each guest's steps, with the count of guests in the match. It must not block: it is told under a
// room's lock.
type Milestones interface {
	Reached(guest string, milestone Milestone, id match.ID, humans int, at time.Time)
}

// Batch is what a keep writes: the rooms still to play, as they are, and the ones that ended or emptied since the last
// keep.
type Batch struct {
	Kept  []match.Kept
	Ended []match.ID
}

// Store keeps the rooms still to play. A kept match holds only the tiles taken since the last keep: Kept reads them all.
type Store interface {
	Kept(ctx context.Context) ([]match.Kept, error)
	Keep(ctx context.Context, batch Batch) error
}

type Rooms struct {
	ground     *ground.Ground
	maxRooms   int
	now        func() time.Time
	milestones Milestones
	store      Store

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
	// The tiles taken since the last keep.
	unsaved *cpcolls.Set[ground.Tile]
	// Whether the store no longer keeps the ended match.
	forgotten bool
	// Whether its last guest left it before it started: it goes without playing.
	emptied bool
}

func New(g *ground.Ground, maxRooms int, now func() time.Time, milestones Milestones, store Store) *Rooms {
	return &Rooms{
		ground: g, maxRooms: maxRooms, now: now, milestones: milestones, store: store, rooms: map[match.ID]*room{},
	}
}

func newRoom(m *match.Match) *room {
	return &room{
		match:     m,
		random:    rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), //nolint:gosec // bots, not secrets.
		listeners: map[int]chan Event{},
		unsaved:   cpcolls.NewSet[ground.Tile](),
	}
}

// Load resumes every room the store keeps, each clock where it was when it was kept.
func (r *Rooms) Load(ctx context.Context) error {
	kept, err := r.store.Kept(ctx)
	if err != nil {
		return fmt.Errorf("failed to read the kept rooms: %w", err)
	}
	now := r.now()
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, k := range kept {
		m, err := k.Restore(r.ground, now)
		if err != nil {
			return fmt.Errorf("failed to resume the match %s: %w", k.ID, err)
		}
		r.rooms[k.ID] = newRoom(m)
	}
	return nil
}

// Play seats the player in a room for flag: the room counting down with a free seat for flag and the most guests,
// else a new room. A guest who waits or plays in a room already gets that room back.
func (r *Rooms) Play(player match.Player, flag ground.Flag, in rules.Rules) (match.ID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if id, ok := r.joinedLocked(player.Guest); ok {
		return id, nil
	}
	if target := r.playTargetLocked(flag); target != nil {
		return target.match.ID(), r.seatLocked(target, player, flag)
	}
	if len(r.rooms) >= r.maxRooms {
		return match.ID{}, ErrFull
	}

	id := match.ID(uuid.New())
	m, err := match.New(id, r.ground, in, player, flag, r.now())
	if err != nil {
		return match.ID{}, err //nolint:wrapcheck // the match names why.
	}
	r.rooms[id] = newRoom(m)
	return id, nil
}

// playTargetLocked is the room Play sends a newcomer for flag to: one whose countdown runs and that has a seat for flag,
// the one with the most guests first, then the one that starts first.
func (r *Rooms) playTargetLocked(flag ground.Flag) *room {
	var (
		best       *room
		bestHumans int
		bestStarts time.Time
	)
	for _, candidate := range r.rooms {
		candidate.mu.Lock()
		fits := !candidate.emptied && candidate.match.Fits(flag)
		summary := candidate.match.Summary()
		candidate.mu.Unlock()
		if !fits {
			continue
		}
		if best == nil || summary.Humans > bestHumans ||
			(summary.Humans == bestHumans && summary.CountdownEnds.Before(bestStarts)) {
			best, bestHumans, bestStarts = candidate, summary.Humans, summary.CountdownEnds
		}
	}
	return best
}

// Join seats the player in the room id, from the list or a link, while it counts down. A guest who plays a match
// elsewhere gets that match back; one who waits in another room leaves it.
func (r *Rooms) Join(id match.ID, player match.Player, flag ground.Flag) (match.ID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	target, ok := r.rooms[id]
	if !ok || target.isEmptied() {
		return match.ID{}, ErrNoRoom
	}
	before, waiting := r.joinedLocked(player.Guest)
	if waiting && before == id {
		return id, nil
	}
	if waiting && r.rooms[before].phase() == match.Playing {
		return before, nil
	}
	if err := r.seatLocked(target, player, flag); err != nil {
		return match.ID{}, err
	}
	if waiting {
		r.rooms[before].leave(player.Guest)
	}
	return id, nil
}

func (r *Rooms) seatLocked(target *room, player match.Player, flag ground.Flag) error {
	target.mu.Lock()
	defer target.mu.Unlock()
	if err := target.match.Join(player, flag, r.now()); err != nil {
		return err //nolint:wrapcheck // the match names why.
	}
	target.changed(r.now(), r.milestones)
	return nil
}

// ChangeFlag moves the guest's seat in the room to flag's nation, while the room counts down.
func (r *Rooms) ChangeFlag(id match.ID, guest string, flag ground.Flag) error {
	found, err := r.room(id)
	if err != nil {
		return err
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	if err := found.match.ChangeFlag(guest, flag, r.now()); err != nil {
		return err //nolint:wrapcheck // the match names why.
	}
	found.changed(r.now(), r.milestones)
	return nil
}

// List is every room still to play, as the public list shows it: the rooms counting down first, the most guests first.
func (r *Rooms) List() []match.Summary {
	r.mu.Lock()
	all := slices.Collect(maps.Values(r.rooms))
	r.mu.Unlock()

	var listed []match.Summary
	for _, found := range all {
		found.mu.Lock()
		if !found.emptied && found.match.Phase() != match.Ended {
			listed = append(listed, found.match.Summary())
		}
		found.mu.Unlock()
	}
	slices.SortFunc(listed, func(a, b match.Summary) int {
		return cmp.Or(
			cmp.Compare(a.Phase, b.Phase),
			cmp.Compare(b.Humans, a.Humans),
			a.CountdownEnds.Compare(b.CountdownEnds),
			bytes.Compare(a.ID[:], b.ID[:]),
		)
	})
	return listed
}

func (rm *room) phase() match.Phase {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	return rm.match.Phase()
}

func (rm *room) isEmptied() bool {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	return rm.emptied
}

// leave takes the guest out of the room it waits in. A room its last guest leaves goes without playing.
func (rm *room) leave(guest string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if rm.match.Leave(guest) != nil {
		return
	}
	if rm.match.Humans() == 0 {
		rm.emptied = true
		return
	}
	snapshot := rm.match.Snapshot()
	rm.tell(Event{State: &snapshot})
}

// changed tells the listeners the room's seats, and starts the match at once when guests hold every seat.
func (rm *room) changed(now time.Time, milestones Milestones) {
	snapshot := rm.match.Snapshot()
	rm.tell(Event{State: &snapshot})
	rm.move(now, milestones)
}

// Joined is the room the guest waits or plays in, if any.
func (r *Rooms) Joined(guest string) (match.ID, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.joinedLocked(guest)
}

func (r *Rooms) joinedLocked(guest string) (match.ID, bool) {
	for id, existing := range r.rooms {
		existing.mu.Lock()
		live := existing.match.Phase() != match.Ended && existing.match.SeatOf(guest) >= 0
		existing.mu.Unlock()
		if live {
			return id, true
		}
	}
	return match.ID{}, false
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
	found.unsaved.Add(take.Tile)
	switch take.Count {
	case 1:
		r.milestones.Reached(guest, FirstClick, id, found.match.Humans(), now)
	case 10:
		r.milestones.Reached(guest, TenClicks, id, found.match.Humans(), now)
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

// Keep writes every room still to play to the store, and forgets the ones that ended.
func (r *Rooms) Keep(ctx context.Context) error {
	now := r.now()
	r.mu.Lock()
	all := maps.Clone(r.rooms)
	r.mu.Unlock()

	var batch Batch
	taken := map[match.ID]*cpcolls.Set[ground.Tile]{}
	for id, found := range all {
		found.mu.Lock()
		switch {
		case found.match.Phase() == match.Ended || found.emptied:
			if !found.forgotten {
				batch.Ended = append(batch.Ended, id)
			}
		default:
			kept := found.match.Kept(now)
			kept.Holds = slices.DeleteFunc(kept.Holds, func(hold match.Hold) bool {
				return !found.unsaved.Contains(hold.Tile)
			})
			batch.Kept = append(batch.Kept, kept)
			taken[id] = found.unsaved
			found.unsaved = cpcolls.NewSet[ground.Tile]()
		}
		found.mu.Unlock()
	}
	if len(batch.Kept) == 0 && len(batch.Ended) == 0 {
		return nil
	}

	err := r.store.Keep(ctx, batch)
	for id, found := range all {
		found.mu.Lock()
		if unsaved, ok := taken[id]; ok && err != nil {
			found.unsaved.AddSet(unsaved)
		}
		if err == nil && slices.Contains(batch.Ended, id) {
			found.forgotten = true
		}
		found.mu.Unlock()
	}
	if err != nil {
		return fmt.Errorf("failed to keep %d rooms: %w", len(batch.Kept), err)
	}
	return nil
}

// Runner moves every room each tick: countdowns, bots, ends, and the ended rooms' removal. It keeps them every few
// seconds, and once more as it stops.
type Runner struct {
	rooms  *Rooms
	logger *slog.Logger
}

func (r *Rooms) Runner(logger *slog.Logger) Runner {
	return Runner{rooms: r, logger: logger}
}

func (Runner) Name() string {
	return "matches rooms"
}

func (r Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	keeps := time.NewTicker(keepEvery)
	defer keeps.Stop()
	for {
		select {
		case <-ctx.Done():
			r.keepOrLog(context.WithoutCancel(ctx))
			r.rooms.closeAll()
			return
		case <-keeps.C:
			r.keepOrLog(ctx)
		case <-ticker.C:
			r.rooms.Tick()
		}
	}
}

func (r Runner) keepOrLog(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, keepTimeout)
	defer cancel()
	if err := r.rooms.Keep(ctx); err != nil {
		r.logger.Error("failed to keep the rooms, retrying next time", slog.Any("error", err))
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
	if rm.emptied {
		return rm.forgotten
	}
	if rm.match.Phase() == match.Ended {
		if now.Sub(rm.endedAt) < linger || !rm.forgotten {
			return false
		}
		for l := range rm.listeners {
			rm.drop(l)
		}
		return true
	}
	rm.move(now, milestones)
	return false
}

func (rm *room) move(now time.Time, milestones Milestones) {
	moment := rm.match.Tick(now, rm.random)
	if moment.Started {
		snapshot := rm.match.Snapshot()
		rm.tell(Event{State: &snapshot})
		rm.reached(snapshot, milestones, MatchStarted, now)
	}
	for i := range moment.Takes {
		rm.tell(Event{Take: &moment.Takes[i]})
		rm.unsaved.Add(moment.Takes[i].Tile)
	}
	if moment.Ended {
		rm.endedAt = now
		snapshot := rm.match.Snapshot()
		rm.tell(Event{State: &snapshot})
		ending := rm.ending()
		rm.tell(Event{End: &ending})
		rm.reached(snapshot, milestones, MatchFinished, now)
	}
}

func (rm *room) reached(snapshot match.Snapshot, milestones Milestones, milestone Milestone, at time.Time) {
	for _, seat := range snapshot.Seats {
		if !seat.Bot {
			milestones.Reached(seat.Guest, milestone, snapshot.ID, rm.match.Humans(), at)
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
