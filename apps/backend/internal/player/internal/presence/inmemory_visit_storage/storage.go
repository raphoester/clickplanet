package inmemory_visit_storage

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/presence"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	MaxVisitsPerTag  = 10
	MaxVisits        = 10_000
	SubscriberBuffer = 256

	pruneInterval = 5 * time.Second
)

type Storage struct {
	clock cptime.Clock

	mu          sync.Mutex
	visits      map[players.AccountID]presence.Visit
	flags       map[players.AccountID]string
	lastKey     uint64
	subscribers *cpcolls.Set[chan presence.Change]
}

func New(clock cptime.Clock) *Storage {
	return &Storage{
		clock:       clock,
		visits:      map[players.AccountID]presence.Visit{},
		subscribers: cpcolls.NewSet[chan presence.Change](),
	}
}

func (s *Storage) Record(visit presence.Visit) {
	s.mu.Lock()
	defer s.mu.Unlock()

	held, known := s.visits[visit.Account()]
	// Browsers can report their selected country, never grant themselves
	// an event flag. Keep the last ordinary country for the return.
	if cpflags.RulesFor(presence.EntryOf(visit).Country()).Temporary {
		visit = visit.WithCountry(presence.EntryOf(held).Country())
	}
	if known {
		visit = visit.Keyed(held.Key())
	} else {
		if len(s.visits) >= MaxVisits {
			return
		}
		s.makeRoomOnTag(visit.Tag())
		s.lastKey++
		visit = visit.Keyed(presence.Key(strconv.FormatUint(s.lastKey, 36)))
	}

	s.visits[visit.Account()] = visit

	if !known || !held.Fresh(s.clock.Now()) || s.entry(held) != s.entry(visit) {
		s.publish(presence.ChangeOf(s.entry(visit)))
	}
}

func (s *Storage) displayed(visit presence.Visit) presence.Visit {
	if flag := s.flags[visit.Account()]; flag != "" {
		return visit.WithCountry(flag)
	}
	return visit
}

func (s *Storage) entry(visit presence.Visit) presence.Entry {
	return presence.EntryOf(s.displayed(visit))
}

// SetFlags replaces the server's view atomically. A change, even after
// reconnecting, updates the same roster line without extending its lifetime.
func (s *Storage) SetFlags(next map[players.AccountID]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	was := s.flags
	s.flags = next
	now := s.clock.Now()
	for account, visit := range s.visits {
		if was[account] != next[account] && visit.Fresh(now) {
			s.publish(presence.ChangeOf(s.entry(visit)))
		}
	}
}

func (s *Storage) Move(from, to players.AccountID, player players.Player) {
	s.mu.Lock()
	defer s.mu.Unlock()

	visit, held := s.visits[from]
	if !held {
		return
	}

	if from != to {
		s.drop(to)
	}

	delete(s.visits, from)
	moved := visit.For(to, player)
	s.visits[to] = moved

	if s.entry(visit) != s.entry(moved) {
		s.publish(presence.ChangeOf(s.entry(moved)))
	}
}

func (s *Storage) Rename(account players.AccountID, username players.Name) {
	s.mu.Lock()
	defer s.mu.Unlock()

	visit, held := s.visits[account]
	if !held {
		return
	}

	renamed := visit.For(account, visit.Player().Renamed(username))
	s.visits[account] = renamed

	if s.entry(visit) != s.entry(renamed) {
		s.publish(presence.ChangeOf(s.entry(renamed)))
	}
}

func (s *Storage) Forget(account players.AccountID) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.drop(account)
}

func (s *Storage) makeRoomOnTag(tag players.Tag) {
	var (
		count  int
		oldest presence.Visit
	)
	for _, held := range s.visits {
		if held.Tag() != tag {
			continue
		}
		count++
		if count == 1 || held.At().Before(oldest.At()) {
			oldest = held
		}
	}

	if count >= MaxVisitsPerTag {
		s.drop(oldest.Account())
	}
}

func (s *Storage) drop(account players.AccountID) {
	visit, held := s.visits[account]
	if !held {
		return
	}

	delete(s.visits, account)
	s.publish(presence.DepartureOf(s.entry(visit)))
}

func (s *Storage) Visits() []presence.Visit {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.held()
}

func (s *Storage) LastVisitAt(account players.AccountID) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.visits[account].At()
}

func (s *Storage) held() []presence.Visit {
	visits := make([]presence.Visit, 0, len(s.visits))
	for _, visit := range s.visits {
		visits = append(visits, s.displayed(visit))
	}
	return visits
}

func (s *Storage) Subscribe(ctx context.Context) ([]presence.Entry, <-chan presence.Change) {
	changes := make(chan presence.Change, SubscriberBuffer)

	s.mu.Lock()
	roster := presence.RosterOf(s.held(), s.clock.Now())
	s.subscribers.Add(changes)
	s.mu.Unlock()

	go func() {
		<-ctx.Done()

		s.mu.Lock()
		defer s.mu.Unlock()

		s.unsubscribe(changes)
	}()

	return roster, changes
}

// publish must run under s.mu, so each subscriber reads changes in order.
func (s *Storage) publish(change presence.Change) {
	var behind []chan presence.Change
	s.subscribers.ForEach(func(changes chan presence.Change) {
		select {
		case changes <- change:
		default:
			behind = append(behind, changes)
		}
	})
	for _, changes := range behind {
		s.unsubscribe(changes)
	}
}

func (s *Storage) unsubscribe(changes chan presence.Change) {
	if !s.subscribers.Contains(changes) {
		return
	}

	s.subscribers.Delete(changes)
	close(changes)
}

func (s *Storage) Prune() {
	now := s.clock.Now()

	s.mu.Lock()
	defer s.mu.Unlock()

	for account, visit := range s.visits {
		if !visit.Fresh(now) {
			s.drop(account)
		}
	}
}

func (s *Storage) Name() string { return "player-presence-prune" }

func (s *Storage) Run(ctx context.Context) {
	ticker := time.NewTicker(pruneInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.Prune()
		case <-ctx.Done():
			return
		}
	}
}
