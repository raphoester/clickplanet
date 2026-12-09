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
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpcolls"
)

var (
	ErrNoRoom   = errors.New("no such match")
	ErrFull     = errors.New("the server holds as many matches as it can")
	ErrNotOwner = errors.New("only the room's owner does that")
	ErrSelf     = errors.New("the owner cannot kick itself")
	ErrKicked   = errors.New("the guest was kicked from the room")
)

const (
	// The tick: the bots' clicks and the clocks move this often.
	tick = 100 * time.Millisecond
	// How long a room whose match ended stays once nobody listens to it: its result shows while a page does, and a page
	// that reconnects finds it.
	linger = 2 * time.Minute
	// A listener this many events behind is dropped: its page reconnects and reads the state again.
	backlog = 512
	// The store keeps every room this often, and once more when the process stops.
	keepEvery   = 2 * time.Second
	keepTimeout = 10 * time.Second
	reportEvery = time.Second
)

type Clock struct {
	Runs bool
	Left time.Duration
}

// State is the room's match whole, with who owns the room and who was kicked from it.
type State struct {
	match.Snapshot
	// The guest who owns the room: its first arrival still in it.
	Owner string
	// The guests kicked from the room: none comes back.
	Kicked []string
	Clock  Clock
}

// Event is one change a listener hears: the whole state, a take, a charge's claim, a bomb that went off, a nation
// knocked out, a box looted, the boxes dropped, a shield placed, a refill used, or the end.
type Event struct {
	Seq       uint64
	State     *State
	Take      *match.Take
	Claim     *match.Claim
	Blast     *match.Blast
	KnockOut  *match.KnockOut
	Loot      *match.Loot
	Dropped   *match.Dropped
	Placement *match.Placement
	Refill    *match.Refilling
	End       *match.Result
}

// Milestone is a step a guest reaches in a match, for the funnel.
type Milestone int

const (
	FirstClick Milestone = iota + 1
	TenClicks
	MatchStarted
	MatchFinished
	// A press on Rematch, told with the match that ended.
	Rematched
	// A rematch's match starts.
	RematchStarted
	// The guest's first bomb in the match.
	BombDropped
	// The guest looted a box.
	BoxLooted
	// The guest's first spread, enclosure, virus and shield in the match.
	SpreadUsed
	EncloseUsed
	VirusUsed
	ShieldPlaced
	RefillUsed
	// The guest's nation is out: wiped out or knocked out.
	KnockedOut
	// The match ended at once, one nation standing alone: told to every guest in it, beside MatchFinished.
	EndedLastStanding
	// The owner held the room's countdown.
	StoppedCountdown
	// The owner ran the room's countdown again.
	RestartedCountdown
	// The owner started the match before its countdown's end.
	StartedNow
	// The owner changed the settings of the room's next match.
	ChangedSettings
)

// Milestones hears each guest's steps, with the count of guests in the match. It must not block: it is told under a
// room's lock.
type Milestones interface {
	Reached(guest string, milestone Milestone, id match.ID, humans int, at time.Time)
	// Played is the board a match started on: once a match.
	Played(id match.ID, board string, at time.Time)
}

type Observer struct {
	OnOpened  func(opening Opening)
	OnStarted func(start Start)
	OnEnded   func(end End)
	OnClosed  func(room match.ID)
	OnCut     func(listeners int64, backlog int)
}

type Opening struct {
	Room  match.ID
	Guest string
	Board string
	Size  rules.Size
}

type Start struct {
	Room    match.ID
	Match   match.ID
	Board   string
	Humans  int
	Bots    int
	Rematch bool
}

type End struct {
	Room   match.ID
	Match  match.ID
	Reason match.EndReason
	Played time.Duration
	Humans int
}

func (o Observer) orNothing() Observer {
	if o.OnOpened == nil {
		o.OnOpened = func(Opening) {}
	}
	if o.OnStarted == nil {
		o.OnStarted = func(Start) {}
	}
	if o.OnEnded == nil {
		o.OnEnded = func(End) {}
	}
	if o.OnClosed == nil {
		o.OnClosed = func(match.ID) {}
	}
	if o.OnCut == nil {
		o.OnCut = func(int64, int) {}
	}
	return o
}

// Batch is what a keep writes: every room's matches as they are, and the matches that went since the last keep.
type Batch struct {
	Kept []match.Kept
	// A closed room's, a result a rematch's start ended, a rematch lobby its last guest left.
	Gone []match.ID
	// The guests of each room whose guests changed since the last keep, by room, written whole. A room whose matches are
	// all gone loses its guests.
	Guests map[match.ID][]Guest
}

// Guest is a guest of a room, in its order of arrival: the first one still in the room owns it.
type Guest struct {
	Guest  string
	Kicked bool
}

// Store keeps the rooms' matches. A kept match holds only the tiles taken since the last keep: Kept reads them all.
type Store interface {
	Kept(ctx context.Context) ([]match.Kept, error)
	// Each room's guests, by room, the first arrival first.
	Guests(ctx context.Context) (map[match.ID][]Guest, error)
	Keep(ctx context.Context, batch Batch) error
}

type Rooms struct {
	// Every board a room may play, by name.
	grounds    map[string]*ground.Ground
	maxRooms   int
	now        func() time.Time
	milestones Milestones
	observer   Observer
	store      Store

	keeping sync.Mutex
	cut     atomic.Int64

	mu    sync.Mutex
	rooms map[match.ID]*room
	gone  []match.ID
}

// A room plays a match, then each rematch, under its first match's id.
type room struct {
	mu    sync.Mutex
	now   func() time.Time
	match *match.Match
	// The match that ended, while the rematch lobby in match counts down: its result shows until the lobby's match starts.
	last   *match.Match
	random *rand.Rand
	// Each listener's events, by the number the room gave it.
	listeners map[int]chan Event
	joined    int
	seq       uint64
	cut       *atomic.Int64
	observer  Observer
	// Since when nobody listens.
	quiet   time.Time
	endedAt time.Time
	// The tiles taken since the last keep, by match.
	unsaved map[match.ID]*cpcolls.Set[ground.Tile]
	// The matches whose rows the next keep deletes.
	gone []match.ID
	// Whether the room goes: its last guest left before its match started, or nobody read its result for a while.
	closed bool
	// Whether the store no longer keeps the closed room.
	forgotten bool
	// The room's guests, the first arrival first. A guest who left goes from it, a kicked one stays, kicked.
	guests []Guest
	// Whether the next keep writes the guests.
	guestsChanged bool
}

// New holds the rooms, each on one of grounds: a room plays the board of its map size.
func New(
	grounds []*ground.Ground, maxRooms int, now func() time.Time, milestones Milestones, observer Observer, store Store,
) *Rooms {
	byName := make(map[string]*ground.Ground, len(grounds))
	for _, g := range grounds {
		byName[g.Name()] = g
	}
	return &Rooms{
		grounds: byName, maxRooms: maxRooms, now: now, milestones: milestones, observer: observer.orNothing(), store: store,
		rooms: map[match.ID]*room{},
	}
}

// ErrNoBoard is a board the server does not hold.
var ErrNoBoard = errors.New("the server holds no such board")

func (r *Rooms) groundOf(board string) (*ground.Ground, error) {
	g, ok := r.grounds[board]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrNoBoard, board)
	}
	return g, nil
}

// onBoard is the rules on g: a capital's shields scale with it.
func onBoard(in rules.Rules, g *ground.Ground) rules.Rules {
	return in.OnBoard(g.CapitalShields())
}

func (r *Rooms) groundFor(size rules.Size) (*ground.Ground, error) {
	board, err := size.Board()
	if err != nil {
		return nil, err //nolint:wrapcheck // the rules name the size.
	}
	return r.groundOf(board)
}

func newRoom(m *match.Match, now func() time.Time, cut *atomic.Int64, observer Observer) *room {
	return &room{
		now:       now,
		cut:       cut,
		observer:  observer,
		match:     m,
		random:    rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), //nolint:gosec // bots, not secrets.
		listeners: map[int]chan Event{},
		quiet:     now(),
		endedAt:   now(),
		unsaved:   map[match.ID]*cpcolls.Set[ground.Tile]{},
	}
}

// Load resumes every room the store keeps, each clock where it was when it was kept: a match, or a result with the
// rematch lobby that follows it.
func (r *Rooms) Load(ctx context.Context, logger *slog.Logger) error {
	kept, err := r.store.Kept(ctx)
	if err != nil {
		return fmt.Errorf("failed to read the kept rooms: %w", err)
	}
	now := r.now()
	r.mu.Lock()
	defer r.mu.Unlock()
	byRoom := map[match.ID][]*match.Kept{}
	for i := range kept {
		byRoom[kept[i].Room] = append(byRoom[kept[i].Room], &kept[i])
	}
	for id, matches := range byRoom {
		restored, err := r.restore(matches, now)
		if err != nil {
			logger.Error("failed to resume a kept room, the boot goes on without it and the next keep deletes its rows",
				slog.String("room", id.String()), slog.Int("matches", len(matches)), slog.Any("error", err))
			for _, k := range matches {
				r.gone = append(r.gone, k.ID)
			}
			continue
		}
		r.rooms[id] = restored
	}
	guests, err := r.store.Guests(ctx)
	if err != nil {
		return fmt.Errorf("failed to read the rooms' guests: %w", err)
	}
	for id, found := range r.rooms {
		found.guests = guests[id]
		if len(found.guests) > 0 {
			continue
		}
		// A room kept with no guests yet: its seats arrived in their order.
		for _, m := range slices.Backward(found.matches()) {
			for _, seat := range m.Snapshot().Seats {
				if !seat.Bot {
					found.arrive(seat.Guest)
				}
			}
		}
	}
	return nil
}

func (r *Rooms) restore(matches []*match.Kept, now time.Time) (*room, error) {
	var restored *room
	for _, k := range matches {
		g, err := r.groundOf(k.Board)
		if err != nil {
			return nil, fmt.Errorf("failed to resume the match %s: %w", k.ID, err)
		}
		m, err := k.Restore(g, now)
		if err != nil {
			return nil, fmt.Errorf("failed to resume the match %s: %w", k.ID, err)
		}
		if restored == nil {
			restored = newRoom(m, r.now, &r.cut, r.observer)
			continue
		}
		if err := restored.resume(m); err != nil {
			return nil, fmt.Errorf("failed to resume the room %s: %w", k.Room, err)
		}
	}
	return restored, nil
}

// resume adds the room's second kept match: an ended one and the rematch lobby that follows it.
func (rm *room) resume(m *match.Match) error {
	ended, next := rm.match, m
	if next.Phase() == match.Ended {
		ended, next = next, ended
	}
	if rm.last != nil || ended.Phase() != match.Ended || next.Phase() != match.Countdown {
		return fmt.Errorf("%w: the room keeps matches in phases %d and %d", match.ErrNotRestorable, ended.Phase(),
			next.Phase())
	}
	rm.match, rm.last = next, ended
	return nil
}

// Play seats the player in a room for flag: the room counting down with a free seat for flag, near flag first, then
// with the most guests, else a new room. A guest who waits or plays in a room already gets that room back.
func (r *Rooms) Play(player match.Player, flag ground.Flag, in rules.Rules) (match.ID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if id, ok := r.joinedLocked(player.Guest); ok {
		return id, nil
	}
	if target := r.playTargetLocked(flag, player.Guest); target != nil {
		return target.match.Room(), r.seatLocked(target, player, flag)
	}
	if r.liveLocked() >= r.maxRooms {
		return match.ID{}, ErrFull
	}

	g, err := r.groundFor(in.Size)
	if err != nil {
		return match.ID{}, err
	}
	id := match.ID(uuid.New())
	m, err := match.New(id, g, onBoard(in, g), player, flag, r.now())
	if err != nil {
		return match.ID{}, err //nolint:wrapcheck // the match names why.
	}
	r.rooms[id] = newRoom(m, r.now, &r.cut, r.observer)
	r.rooms[id].arrive(player.Guest)
	r.observer.OnOpened(Opening{Room: id, Guest: player.Guest, Board: g.Name(), Size: in.Size})
	return id, nil
}

// liveLocked is how many rooms wait or play: a result costs the server little.
func (r *Rooms) liveLocked() int {
	live := 0
	for _, found := range r.rooms {
		if found.phase() != match.Ended {
			live++
		}
	}
	return live
}

// playTargetLocked is the room Play sends a newcomer for flag to: one whose countdown runs and is not stopped, that has
// a seat for flag and that never kicked the guest, one whose nations are near flag first, then the one with the most
// guests, then the one that starts first.
func (r *Rooms) playTargetLocked(flag ground.Flag, guest string) *room {
	var (
		best     *room
		bestRank target
	)
	for _, candidate := range r.rooms {
		candidate.mu.Lock()
		fits := !candidate.closed && !candidate.kicked(guest) && !candidate.match.Stopped() && candidate.match.Fits(flag)
		rank := target{near: fits && candidate.match.Near(flag)}
		summary := candidate.match.Summary()
		candidate.mu.Unlock()
		if !fits {
			continue
		}
		rank.humans, rank.starts = summary.Humans, summary.CountdownEnds
		if best == nil || rank.beats(bestRank) {
			best, bestRank = candidate, rank
		}
	}
	return best
}

// target is how Play ranks a room for a newcomer.
type target struct {
	near   bool
	humans int
	starts time.Time
}

func (t target) beats(other target) bool {
	if t.near != other.near {
		return t.near
	}
	if t.humans != other.humans {
		return t.humans > other.humans
	}
	return t.starts.Before(other.starts)
}

// Join seats the player in the room id, from the list or a link, while it counts down. A guest who plays a match
// elsewhere gets that match back; one who waits in another room leaves it.
func (r *Rooms) Join(id match.ID, player match.Player, flag ground.Flag) (match.ID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.moveLocked(id, player, func(target *room) error { return r.seatLocked(target, player, flag) })
}

// Rematch seats the guest, who had a seat in the room's match that ended, in the room's next match, for the same flag:
// the first press opens its lobby, whose countdown never resets. Seated like Join.
func (r *Rooms) Rematch(id match.ID, player match.Player) (match.ID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.moveLocked(id, player, func(target *room) error { return target.rematch(player, r.milestones) })
}

// moveLocked seats the player in the room id, by seat. A guest who plays a match elsewhere gets that match back; one
// who waits in another room leaves it.
func (r *Rooms) moveLocked(id match.ID, player match.Player, seat func(target *room) error) (match.ID, error) {
	target, ok := r.rooms[id]
	if !ok || target.isClosed() {
		return match.ID{}, ErrNoRoom
	}
	if target.isKicked(player.Guest) {
		return match.ID{}, ErrKicked
	}
	before, waiting := r.joinedLocked(player.Guest)
	if waiting && before == id {
		return id, nil
	}
	if waiting && r.rooms[before].phase() == match.Playing {
		return before, nil
	}
	if err := seat(target); err != nil {
		return match.ID{}, err
	}
	if waiting {
		r.rooms[before].leave(player.Guest)
	}
	return id, nil
}

func (rm *room) rematch(player match.Player, milestones Milestones) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	now := rm.now()
	ended := rm.ended()
	switch {
	case ended == nil && rm.match.Phase() == match.Playing:
		return match.ErrStarted
	case ended == nil:
		return match.ErrNotSeated
	case ended == rm.match:
		next, err := ended.Next(match.ID(uuid.New()), player, now)
		if err != nil {
			return err //nolint:wrapcheck // the match names why.
		}
		rm.match, rm.last = next, ended
	default:
		flag, ok := ended.FlagOf(player.Guest)
		if !ok {
			return match.ErrNotSeated
		}
		if err := rm.match.Join(player, flag); err != nil {
			return err //nolint:wrapcheck // the match names why.
		}
	}
	milestones.Reached(player.Guest, Rematched, ended.ID(), ended.Humans(), now)
	rm.arrive(player.Guest)
	rm.changed(now, milestones)
	return nil
}

// ended is the room's match that ended, whose result shows: none once a rematch started.
func (rm *room) ended() *match.Match {
	if rm.last != nil {
		return rm.last
	}
	if rm.match.Phase() == match.Ended {
		return rm.match
	}
	return nil
}

func (r *Rooms) seatLocked(target *room, player match.Player, flag ground.Flag) error {
	target.mu.Lock()
	defer target.mu.Unlock()
	if err := target.match.Join(player, flag); err != nil {
		return err //nolint:wrapcheck // the match names why.
	}
	target.arrive(player.Guest)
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
	if err := found.match.ChangeFlag(guest, flag); err != nil {
		return err //nolint:wrapcheck // the match names why.
	}
	found.changed(r.now(), r.milestones)
	return nil
}

// Rename gives the guest's seat its new name in the room it waits in.
func (r *Rooms) Rename(guest, name string) {
	r.mu.Lock()
	all := slices.Collect(maps.Values(r.rooms))
	r.mu.Unlock()

	for _, found := range all {
		found.mu.Lock()
		if found.match.Rename(guest, name) {
			found.tellState()
		}
		found.mu.Unlock()
	}
}

// List is every room still to play, as the public list shows it: the rooms counting down first, the most guests first.
func (r *Rooms) List() []match.Summary {
	r.mu.Lock()
	all := slices.Collect(maps.Values(r.rooms))
	r.mu.Unlock()

	var listed []match.Summary
	for _, found := range all {
		found.mu.Lock()
		if !found.closed && found.match.Phase() != match.Ended {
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

func (rm *room) isClosed() bool {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	return rm.closed
}

// leave takes the guest out of the room it waits in. A room its last guest leaves goes without playing; a rematch
// lobby its last guest leaves goes, and the result it followed shows again.
func (rm *room) leave(guest string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	_ = rm.leaveLocked(guest)
}

func (rm *room) leaveLocked(guest string) error {
	if err := rm.match.Leave(guest); err != nil {
		return err //nolint:wrapcheck // the match names why.
	}
	rm.depart(guest)
	if rm.match.Humans() == 0 && rm.last == nil {
		rm.closed = true
		return nil
	}
	if rm.match.Humans() == 0 {
		rm.forget(rm.match.ID())
		rm.match, rm.last, rm.quiet = rm.last, nil, rm.now()
	}
	rm.tellState()
	return nil
}

// Leave takes the guest out of the room, at its word, and out of every result it read: it goes home. It leaves a room
// that waits, a result, or a match that plays once its nation is out.
func (r *Rooms) Leave(id match.ID, guest string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	found, ok := r.rooms[id]
	if !ok {
		return ErrNoRoom
	}
	if err := found.leaveAt(guest); err != nil {
		return err
	}
	for other, existing := range r.rooms {
		if other != id {
			existing.mu.Lock()
			existing.depart(guest)
			existing.mu.Unlock()
		}
	}
	return nil
}

func (rm *room) leaveAt(guest string) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	switch {
	case rm.closed:
		return ErrNoRoom
	case rm.kicked(guest):
		return ErrKicked
	case rm.match.Phase() == match.Countdown && rm.match.SeatOf(guest) >= 0:
		return rm.leaveLocked(guest)
	case !rm.present(guest):
		return match.ErrNotSeated
	case rm.match.Phase() == match.Playing && !rm.match.OutFor(guest):
		return match.ErrStarted
	}
	rm.walkOut(guest)
	return nil
}

func (rm *room) walkOut(guest string) {
	rm.depart(guest)
	if rm.owner() == "" {
		rm.closed = true
		return
	}
	rm.tellState()
}

// forget drops a match the room no longer holds: the next keep deletes its rows.
func (rm *room) forget(id match.ID) {
	rm.gone = append(rm.gone, id)
	delete(rm.unsaved, id)
}

func (rm *room) unsavedOf(id match.ID) *cpcolls.Set[ground.Tile] {
	unsaved, ok := rm.unsaved[id]
	if !ok {
		unsaved = cpcolls.NewSet[ground.Tile]()
		rm.unsaved[id] = unsaved
	}
	return unsaved
}

// changed tells the listeners the room's seats, and starts the match at once when guests hold every seat.
func (rm *room) changed(now time.Time, milestones Milestones) {
	rm.tellState()
	rm.move(now, milestones)
}

// Current is the room the guest waits or plays in, else the room whose result it had a seat in, the latest first.
func (r *Rooms) Current(guest string) (match.ID, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if id, ok := r.joinedLocked(guest); ok {
		return id, true
	}
	var (
		current match.ID
		latest  time.Time
		found   bool
	)
	for id, existing := range r.rooms {
		existing.mu.Lock()
		ended := existing.ended()
		seated := !existing.closed && ended != nil && ended.SeatOf(guest) >= 0 && existing.staying(guest)
		endedAt := existing.endedAt
		existing.mu.Unlock()
		if seated && (!found || endedAt.After(latest)) {
			current, latest, found = id, endedAt, true
		}
	}
	return current, found
}

func (r *Rooms) joinedLocked(guest string) (match.ID, bool) {
	for id, existing := range r.rooms {
		existing.mu.Lock()
		live := existing.match.Phase() != match.Ended && existing.match.SeatOf(guest) >= 0 && existing.staying(guest)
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

// Click is the guest's take of tile, with the charge it switched on, told to the room's listeners.
func (r *Rooms) Click(id match.ID, guest string, tile ground.Tile, use match.Use) (match.Budget, error) {
	var budget match.Budget
	err := r.play(id, guest, func(found *room, now time.Time) ([]match.Change, error) {
		changes, err := found.match.Click(guest, tile, use, now, found.random)
		budget = found.match.BudgetOf(guest, now)
		if len(changes) > 0 && changes[0].Take != nil {
			budget.Spent = changes[0].Take.Cost
		}
		return changes, err //nolint:wrapcheck // the match names why.
	})
	return budget, err
}

// UseVirus is the guest's virus on tile, told to the room's listeners.
func (r *Rooms) UseVirus(id match.ID, guest string, tile ground.Tile) error {
	return r.play(id, guest, func(found *room, now time.Time) ([]match.Change, error) {
		return found.match.UseVirus(guest, tile, now, found.random) //nolint:wrapcheck // the match names why.
	})
}

// Drop is the guest's bomb on tile, told to the room's listeners.
func (r *Rooms) Drop(id match.ID, guest string, tile ground.Tile) (match.Blast, error) {
	var blast match.Blast
	err := r.play(id, guest, func(found *room, _ time.Time) ([]match.Change, error) {
		var err error
		blast, err = found.match.Drop(guest, tile)
		if err != nil {
			return nil, err //nolint:wrapcheck // the match names why.
		}
		return []match.Change{{Blast: &blast}}, nil
	})
	return blast, err
}

// PlaceShield is the guest's shield on tile, told to the room's listeners.
func (r *Rooms) PlaceShield(id match.ID, guest string, tile ground.Tile) (match.Placement, error) {
	var placement match.Placement
	err := r.play(id, guest, func(found *room, _ time.Time) ([]match.Change, error) {
		var err error
		placement, err = found.match.PlaceShield(guest, tile)
		if err != nil {
			return nil, err //nolint:wrapcheck // the match names why.
		}
		return []match.Change{{Placement: &placement}}, nil
	})
	return placement, err
}

// UseRefill is the guest's refill, told to the room's listeners.
func (r *Rooms) UseRefill(id match.ID, guest string) (match.Refilling, error) {
	var refilling match.Refilling
	err := r.play(id, guest, func(found *room, now time.Time) ([]match.Change, error) {
		var err error
		refilling, err = found.match.UseRefill(guest, now)
		if err != nil {
			return nil, err //nolint:wrapcheck // the match names why.
		}
		return []match.Change{{Refill: &refilling}}, nil
	})
	return refilling, err
}

// play runs one call of the guest's on the room's match, and tells what it changed.
func (r *Rooms) play(id match.ID, guest string, call func(found *room, now time.Time) ([]match.Change, error)) error {
	found, err := r.room(id)
	if err != nil {
		return err
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	if found.kicked(guest) {
		return ErrKicked
	}
	now := r.now()
	changes, err := call(found, now)
	if err != nil {
		return err
	}
	found.apply(changes, now, r.milestones)
	return nil
}

// apply tells each change, in order, marks the tiles it wrote for the next keep, tells the funnel the guests' steps,
// and ends the match when one nation stands alone.
func (rm *room) apply(changes []match.Change, now time.Time, milestones Milestones) {
	var fall match.Fall
	unsaved := rm.unsavedOf(rm.match.ID())
	for _, change := range changes {
		switch {
		case change.Take != nil:
			rm.tell(Event{Take: change.Take})
			if !change.Take.Struck {
				unsaved.Add(change.Take.Tile)
				rm.clicked(*change.Take, now, milestones)
			}
			rm.fallen(change.Take.Fall, unsaved)
			fall = joinFall(fall, change.Take.Fall)
		case change.Claim != nil:
			rm.tell(Event{Claim: change.Claim})
			for _, take := range change.Claim.Takes {
				if !take.Struck {
					unsaved.Add(take.Tile)
				}
			}
			rm.used(change.Claim.Seat, change.Claim.Kind, now, milestones)
			rm.fallen(change.Claim.Fall, unsaved)
			fall = joinFall(fall, change.Claim.Fall)
		case change.Blast != nil:
			rm.tell(Event{Blast: change.Blast})
			for _, tile := range change.Blast.Cleared {
				unsaved.Add(tile)
			}
			rm.used(change.Blast.Seat, match.Bomb, now, milestones)
			rm.fallen(change.Blast.Fall, unsaved)
			fall = joinFall(fall, change.Blast.Fall)
		case change.Loot != nil:
			rm.tell(Event{Loot: change.Loot})
			rm.reachedBy(change.Loot.Seat, BoxLooted, now, milestones)
		case change.Dropped != nil:
			rm.tell(Event{Dropped: change.Dropped})
		case change.Placement != nil:
			rm.tell(Event{Placement: change.Placement})
			rm.used(change.Placement.Seat, match.Shield, now, milestones)
		case change.Refill != nil:
			rm.tell(Event{Refill: change.Refill})
			rm.used(change.Refill.Seat, match.Refill, now, milestones)
		}
	}
	rm.fell(fall, now, milestones)
}

// fallen marks the land a change cut off for the next keep, and tells each knock-out after it, with the land it blanked
// or handed over.
func (rm *room) fallen(fall match.Fall, unsaved *cpcolls.Set[ground.Tile]) {
	for _, tile := range fall.Cut {
		unsaved.Add(tile)
	}
	for _, knockOut := range fall.KnockOuts {
		rm.tell(Event{KnockOut: &knockOut})
		for _, tiles := range [][]ground.Tile{knockOut.Taken, knockOut.Cleared, knockOut.Cut} {
			for _, tile := range tiles {
				unsaved.Add(tile)
			}
		}
	}
}

func joinFall(a, b match.Fall) match.Fall {
	return match.Fall{Out: append(a.Out, b.Out...), Ended: a.Ended || b.Ended}
}

// clicked tells the funnel a guest's first and tenth take.
func (rm *room) clicked(take match.Take, now time.Time, milestones Milestones) {
	switch take.Count {
	case 1:
		rm.reachedBy(take.Seat, FirstClick, now, milestones)
	case 10:
		rm.reachedBy(take.Seat, TenClicks, now, milestones)
	}
}

func (rm *room) used(seat int, kind match.Kind, now time.Time, milestones Milestones) {
	step := map[match.Kind]Milestone{
		match.Spread: SpreadUsed, match.Enclose: EncloseUsed, match.Virus: VirusUsed, match.Bomb: BombDropped,
		match.Shield: ShieldPlaced, match.Refill: RefillUsed,
	}[kind]
	rm.reachedBy(seat, step, now, milestones)
}

// reachedBy tells the funnel the seat's step, when a guest holds it.
func (rm *room) reachedBy(seat int, milestone Milestone, now time.Time, milestones Milestones) {
	guest := rm.match.GuestOf(seat)
	if guest == "" {
		return
	}
	milestones.Reached(guest, milestone, rm.match.ID(), rm.match.Humans(), now)
}

// fell tells the funnel the guests whose nation a change put out, and ends the match when one nation stands alone.
func (rm *room) fell(fall match.Fall, now time.Time, milestones Milestones) {
	if len(fall.Out) > 0 {
		snapshot := rm.match.Snapshot()
		for _, seat := range snapshot.Seats {
			if !seat.Bot && slices.Contains(fall.Out, seat.Nation) {
				milestones.Reached(seat.Guest, KnockedOut, snapshot.ID, rm.match.Humans(), now)
			}
		}
	}
	if fall.Ended {
		rm.finish(now, milestones)
	}
}

// Subscription is a listener's view of a room: the state as it opened, then each change. Events closes when the room
// goes, or when the listener falls behind.
type Subscription struct {
	State State
	Seq   uint64
	Clock func() Clock
	// How the room's last match ended, for a listener that comes after the end: a rematch lobby may count down in State.
	Ended  *match.Result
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
	var ended *match.Result
	if last := found.ended(); last != nil {
		result := last.Result()
		ended = &result
	}
	return Subscription{
		State: found.state(),
		Seq:   found.seq,
		Clock: func() Clock {
			found.mu.Lock()
			defer found.mu.Unlock()
			return clockOf(found.match.Snapshot(), found.now())
		},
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
	rm.seq++
	event.Seq = rm.seq
	for l, events := range rm.listeners {
		select {
		case events <- event:
		default:
			rm.drop(l)
			rm.cut.Add(1)
		}
	}
}

func (r *Rooms) ReportCut() {
	if cut := r.cut.Swap(0); cut > 0 {
		r.observer.OnCut(cut, backlog)
	}
}

type Census struct {
	Countdown int
	Playing   int
	Ended     int
	Listeners int
}

func (r *Rooms) Census() Census {
	r.mu.Lock()
	all := slices.Collect(maps.Values(r.rooms))
	r.mu.Unlock()

	var census Census
	for _, found := range all {
		found.mu.Lock()
		switch found.match.Phase() {
		case match.Countdown:
			census.Countdown++
		case match.Playing:
			census.Playing++
		case match.Ended:
			census.Ended++
		}
		census.Listeners += len(found.listeners)
		found.mu.Unlock()
	}
	return census
}

func clockOf(snapshot match.Snapshot, now time.Time) Clock {
	switch snapshot.Phase {
	case match.Countdown:
		if snapshot.Stopped {
			return Clock{}
		}
		return Clock{Runs: true, Left: max(0, snapshot.CountdownEnds.Sub(now))}
	case match.Playing:
		return Clock{Runs: true, Left: max(0, snapshot.EndsAt.Sub(now))}
	case match.Ended:
	}
	return Clock{}
}

func (rm *room) drop(l int) {
	events, ok := rm.listeners[l]
	if !ok {
		return
	}
	delete(rm.listeners, l)
	close(events)
	if len(rm.listeners) == 0 {
		rm.quiet = rm.now()
	}
}

// matches is what the room holds: its match, and the result a rematch lobby follows.
func (rm *room) matches() []*match.Match {
	if rm.last != nil {
		return []*match.Match{rm.match, rm.last}
	}
	return []*match.Match{rm.match}
}

// Keep writes every room's matches to the store, and deletes the ones that went.
func (r *Rooms) Keep(ctx context.Context) error {
	r.keeping.Lock()
	defer r.keeping.Unlock()

	now := r.now()
	r.mu.Lock()
	all := maps.Clone(r.rooms)
	lost := r.gone
	r.gone = nil
	r.mu.Unlock()

	batch := Batch{Gone: slices.Clone(lost)}
	taken := map[*room]map[match.ID]*cpcolls.Set[ground.Tile]{}
	gone := map[*room]int{}
	for _, found := range all {
		found.mu.Lock()
		switch {
		case found.closed && found.forgotten:
		case found.closed:
			batch.Gone = append(batch.Gone, found.gone...)
			for _, m := range found.matches() {
				batch.Gone = append(batch.Gone, m.ID())
			}
		default:
			taken[found] = map[match.ID]*cpcolls.Set[ground.Tile]{}
			for _, m := range found.matches() {
				unsaved := found.unsaved[m.ID()]
				kept := m.Kept(now)
				kept.Holds = slices.DeleteFunc(kept.Holds, func(hold match.Hold) bool { return !unsaved.Contains(hold.Tile) })
				kept.Cleared = cleared(unsaved, kept.Holds)
				batch.Kept = append(batch.Kept, kept)
				taken[found][m.ID()] = unsaved
				delete(found.unsaved, m.ID())
			}
			if found.guestsChanged {
				if batch.Guests == nil {
					batch.Guests = map[match.ID][]Guest{}
				}
				batch.Guests[found.match.Room()] = slices.Clone(found.guests)
				found.guestsChanged = false
			}
			batch.Gone = append(batch.Gone, found.gone...)
			gone[found] = len(found.gone)
		}
		found.mu.Unlock()
	}
	if len(batch.Kept) == 0 && len(batch.Gone) == 0 && len(batch.Guests) == 0 {
		return nil
	}

	err := r.store.Keep(ctx, batch)
	for _, found := range all {
		found.mu.Lock()
		switch {
		case err != nil:
			for id, unsaved := range taken[found] {
				if unsaved != nil {
					found.unsavedOf(id).AddSet(unsaved)
				}
			}
			if _, ok := batch.Guests[found.match.Room()]; ok {
				found.guestsChanged = true
			}
		case found.closed:
			found.forgotten = true
		default:
			found.gone = found.gone[gone[found]:]
		}
		found.mu.Unlock()
	}
	if err != nil {
		r.mu.Lock()
		r.gone = append(lost, r.gone...)
		r.mu.Unlock()
		return fmt.Errorf("failed to keep %d matches: %w", len(batch.Kept), err)
	}
	return nil
}

// cleared is every tile taken since the last keep that no take holds now: a bomb, a cut or a knock-out blanked it.
func cleared(unsaved *cpcolls.Set[ground.Tile], holds []match.Hold) []ground.Tile {
	held := cpcolls.NewSet[ground.Tile]()
	for _, hold := range holds {
		held.Add(hold.Tile)
	}
	var tiles []ground.Tile
	unsaved.ForEach(func(tile ground.Tile) {
		if !held.Contains(tile) {
			tiles = append(tiles, tile)
		}
	})
	slices.Sort(tiles)
	return tiles
}

// Runner moves every room each tick: countdowns, bots, ends, and the closed rooms' removal. It keeps them every few
// seconds, and once more as it stops.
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
	var ticking sync.WaitGroup
	ticking.Go(func() { r.tickUntilDone(ctx) })

	keeps := time.NewTicker(keepEvery)
	defer keeps.Stop()
	for {
		select {
		case <-ctx.Done():
			ticking.Wait()
			r.keep(context.WithoutCancel(ctx))
			r.rooms.closeAll()
			return
		case <-keeps.C:
			r.keep(ctx)
		}
	}
}

func (r Runner) tickUntilDone(ctx context.Context) {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	reports := time.NewTicker(reportEvery)
	defer reports.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.rooms.Tick()
		case <-reports.C:
			r.rooms.ReportCut()
		}
	}
}

func (r Runner) keep(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, keepTimeout)
	defer cancel()
	_ = r.rooms.Keep(ctx)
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
			r.observer.OnClosed(id)
		}
	}
}

// advance moves the room to now, and says whether it is done with. A result nobody reads for a while closes its room;
// a closed room goes once the store no longer keeps it.
func (rm *room) advance(now time.Time, milestones Milestones) bool {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if rm.closed {
		if rm.forgotten {
			for l := range rm.listeners {
				rm.drop(l)
			}
		}
		return rm.forgotten
	}
	if rm.match.Phase() == match.Ended {
		rm.closed = len(rm.listeners) == 0 && now.Sub(rm.quiet) >= linger
		return false
	}
	rm.move(now, milestones)
	return false
}

func (rm *room) move(now time.Time, milestones Milestones) {
	moment := rm.match.Tick(now, rm.random)
	if moment.Started {
		rm.started(now, milestones)
	}
	rm.apply(moment.Changes, now, milestones)
	if moment.Ended && len(moment.Changes) == 0 {
		rm.finish(now, milestones)
	}
}

// started tells the start: the result a rematch followed goes.
func (rm *room) started(now time.Time, milestones Milestones) {
	before := rm.last
	if rm.last != nil {
		rm.forget(rm.last.ID())
		rm.last = nil
	}
	snapshot := rm.tellState().Snapshot
	milestones.Played(snapshot.ID, snapshot.Board, now)
	humans := rm.match.Humans()
	rm.observer.OnStarted(Start{
		Room: snapshot.Room, Match: snapshot.ID, Board: snapshot.Board, Humans: humans, Bots: len(snapshot.Seats) - humans,
		Rematch: rm.match.IsRematch(),
	})
	rm.reached(snapshot, milestones, MatchStarted, now)
	if rm.match.IsRematch() && before != nil {
		rm.rematchStarted(snapshot, before, milestones, now)
	}
}

// finish tells the end: the state, then the result.
func (rm *room) finish(now time.Time, milestones Milestones) {
	rm.endedAt, rm.quiet = now, now
	snapshot := rm.tellState().Snapshot
	result := rm.match.Result()
	rm.tell(Event{End: &result})
	rm.observer.OnEnded(End{
		Room: snapshot.Room, Match: snapshot.ID, Reason: result.Reason,
		Played: snapshot.Settings.Length - max(0, snapshot.EndsAt.Sub(now)), Humans: rm.match.Humans(),
	})
	rm.reached(snapshot, milestones, MatchFinished, now)
	if result.Reason == match.LastStanding {
		rm.reached(snapshot, milestones, EndedLastStanding, now)
	}
}

// rematchStarted tells the start of a rematch for the guests who had a seat in the room's match before it: one who came
// by Play, the list or the link plays a first match there.
func (rm *room) rematchStarted(snapshot match.Snapshot, before *match.Match, milestones Milestones, at time.Time) {
	for _, seat := range snapshot.Seats {
		if !seat.Bot && before.SeatOf(seat.Guest) >= 0 {
			milestones.Reached(seat.Guest, RematchStarted, snapshot.ID, rm.match.Humans(), at)
		}
	}
}

func (rm *room) reached(snapshot match.Snapshot, milestones Milestones, milestone Milestone, at time.Time) {
	for _, seat := range snapshot.Seats {
		if !seat.Bot {
			milestones.Reached(seat.Guest, milestone, snapshot.ID, rm.match.Humans(), at)
		}
	}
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

// tellState tells the listeners the room's state whole.
func (rm *room) tellState() State {
	state := rm.state()
	rm.tell(Event{State: &state})
	return state
}

func (rm *room) state() State {
	var kicked []string
	for _, g := range rm.guests {
		if g.Kicked {
			kicked = append(kicked, g.Guest)
		}
	}
	snapshot := rm.match.Snapshot()
	return State{Snapshot: snapshot, Owner: rm.owner(), Kicked: kicked, Clock: clockOf(snapshot, rm.now())}
}

// arrive puts the guest last among the room's guests, unless it is one already.
func (rm *room) arrive(guest string) {
	if slices.ContainsFunc(rm.guests, func(g Guest) bool { return g.Guest == guest }) {
		return
	}
	rm.guests = append(rm.guests, Guest{Guest: guest})
	rm.guestsChanged = true
}

// depart takes the guest out of the room's guests, unless it was kicked: it comes back last.
func (rm *room) depart(guest string) {
	stayed := slices.DeleteFunc(slices.Clone(rm.guests), func(g Guest) bool { return g == Guest{Guest: guest} })
	if len(stayed) != len(rm.guests) {
		rm.guests, rm.guestsChanged = stayed, true
	}
}

// staying is whether the guest is among the room's guests: neither kicked nor gone.
func (rm *room) staying(guest string) bool {
	return slices.Contains(rm.guests, Guest{Guest: guest})
}

// present is whether the guest has a seat in the room: in its match, or in the result it shows.
func (rm *room) present(guest string) bool {
	return slices.ContainsFunc(rm.matches(), func(m *match.Match) bool { return m.SeatOf(guest) >= 0 })
}

func (rm *room) kicked(guest string) bool {
	return slices.Contains(rm.guests, Guest{Guest: guest, Kicked: true})
}

func (rm *room) isKicked(guest string) bool {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	return rm.kicked(guest)
}

// owner is the room's first arrival still in it, kicked or not: the guests who left go from the list first, so the
// next oldest owns the room. None when no guest is left.
func (rm *room) owner() string {
	stayed := slices.DeleteFunc(slices.Clone(rm.guests), func(g Guest) bool { return !g.Kicked && !rm.present(g.Guest) })
	if len(stayed) != len(rm.guests) {
		rm.guests, rm.guestsChanged = stayed, true
	}
	for _, g := range rm.guests {
		if !g.Kicked {
			return g.Guest
		}
	}
	return ""
}

// Kick takes the guest out of the room for good, at its owner's word. In a lobby its seat goes; in a match that plays
// its seat stays and takes no more clicks; a result keeps its line. It never comes back to the room.
func (r *Rooms) Kick(id match.ID, owner, guest string) error {
	found, err := r.room(id)
	if err != nil {
		return err
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	switch {
	case found.closed:
		return ErrNoRoom
	case found.owner() != owner:
		return ErrNotOwner
	case guest == owner:
		return ErrSelf
	case !found.present(guest) || found.kicked(guest):
		return match.ErrNotSeated
	}
	for i := range found.guests {
		if found.guests[i].Guest == guest {
			found.guests[i].Kicked = true
		}
	}
	found.guestsChanged = true
	if found.match.Phase() == match.Countdown && found.match.SeatOf(guest) >= 0 {
		return found.leaveLocked(guest)
	}
	found.tellState()
	return nil
}

// Member is the match the guest is in, in the room id: the room's match, or the result it shows. A guest with no seat
// there is match.ErrNotSeated, a kicked one ErrKicked. It answers how many guests the match has too.
func (r *Rooms) Member(id match.ID, guest string) (match.ID, int, error) {
	found, err := r.room(id)
	if err != nil {
		return match.ID{}, 0, err
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	if found.closed {
		return match.ID{}, 0, ErrNoRoom
	}
	if found.kicked(guest) {
		return match.ID{}, 0, ErrKicked
	}
	for _, m := range found.matches() {
		if m.SeatOf(guest) >= 0 {
			return m.ID(), m.Humans(), nil
		}
	}
	return match.ID{}, 0, match.ErrNotSeated
}

// Stop holds the room's countdown, at its owner's word: Play sends no newcomer there until it runs again.
func (r *Rooms) Stop(id match.ID, owner string) error {
	return r.owned(id, owner, StoppedCountdown, func(found *room, now time.Time) error {
		if err := found.match.Stop(); err != nil {
			return err //nolint:wrapcheck // the match names why.
		}
		found.changed(now, r.milestones)
		return nil
	})
}

// Restart runs the room's countdown again, whole, at its owner's word.
func (r *Rooms) Restart(id match.ID, owner string) error {
	return r.owned(id, owner, RestartedCountdown, func(found *room, now time.Time) error {
		if err := found.match.Restart(now); err != nil {
			return err //nolint:wrapcheck // the match names why.
		}
		found.changed(now, r.milestones)
		return nil
	})
}

// StartNow starts the room's match with the guests in it and bots more, at its owner's word.
func (r *Rooms) StartNow(id match.ID, owner string, bots int) error {
	return r.owned(id, owner, StartedNow, func(found *room, now time.Time) error {
		if err := found.match.StartNow(bots, now, found.random); err != nil {
			return err //nolint:wrapcheck // the match names why.
		}
		found.started(now, r.milestones)
		return nil
	})
}

// Configure gives the room's next match the owner's settings, when the room offers them.
func (r *Rooms) Configure(id match.ID, owner string, settings rules.Settings) error {
	return r.owned(id, owner, ChangedSettings, func(found *room, now time.Time) error {
		if err := rules.TheOffer().Allows(settings); err != nil {
			return err //nolint:wrapcheck // the rules name why.
		}
		g, err := r.groundFor(settings.Size)
		if err != nil {
			return err
		}
		if err := found.match.Configure(onBoard(found.match.Rules().With(settings), g), g); err != nil {
			return err //nolint:wrapcheck // the match names why.
		}
		found.changed(now, r.milestones)
		return nil
	})
}

// owned makes the owner's change to the room, and tells the funnel.
func (r *Rooms) owned(id match.ID, owner string, milestone Milestone, change func(found *room, now time.Time) error) error {
	found, err := r.room(id)
	if err != nil {
		return err
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	switch {
	case found.closed:
		return ErrNoRoom
	case found.owner() != owner:
		return ErrNotOwner
	}
	now := r.now()
	if err := change(found, now); err != nil {
		return err
	}
	r.milestones.Reached(owner, milestone, found.match.ID(), found.match.Humans(), now)
	return nil
}
