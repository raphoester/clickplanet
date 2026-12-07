//go:build testing

package inmemory_arena_store

import (
	"context"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var _ arenas.Store = (*Store)(nil)

func New() *Store {
	return &Store{
		judged: map[moments.RoundID]moments.Judgement{}, opened: cpcolls.NewSet[moments.RoundID](),
		closed: cpcolls.NewSet[moments.RoundID](), ends: map[moments.RoundID]time.Time{},
	}
}

// Store keeps the arena battles in maps.
type Store struct {
	mu     sync.Mutex
	judged map[moments.RoundID]moments.Judgement
	opened *cpcolls.Set[moments.RoundID]
	closed *cpcolls.Set[moments.RoundID]
	ends   map[moments.RoundID]time.Time
}

func (s *Store) KeepJudged(_ context.Context, judgement moments.Judgement) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.judged[judgement.Round]; ok {
		return false, nil
	}
	s.judged[judgement.Round] = judgement
	return true, nil
}

func (s *Store) KeepOpened(_ context.Context, arena moments.RoundID, endsAt time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.opened.Contains(arena) {
		return false, nil
	}
	s.opened.Add(arena)
	s.ends[arena] = endsAt.UTC()
	return true, nil
}

func (s *Store) KeepEnd(_ context.Context, arena moments.RoundID, endsAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.opened.Contains(arena) {
		s.ends[arena] = endsAt.UTC()
	}
	return nil
}

func (s *Store) KeepClosed(_ context.Context, arena moments.RoundID) (bool, error) {
	return s.keep(s.closed, arena)
}

func (s *Store) keep(in *cpcolls.Set[moments.RoundID], arena moments.RoundID) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if in.Contains(arena) {
		return false, nil
	}
	in.Add(arena)
	return true, nil
}

func (s *Store) ArenasKept(context.Context) (moments.ArenasKept, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var kept moments.ArenasKept
	for _, judgement := range s.judged {
		kept.Judged = append(kept.Judged, judgement)
	}
	s.opened.ForEach(func(arena moments.RoundID) { kept.Opened = append(kept.Opened, arena) })
	s.closed.ForEach(func(arena moments.RoundID) { kept.Closed = append(kept.Closed, arena) })
	for arena, endsAt := range s.ends {
		kept.Ends = append(kept.Ends, moments.ArenaEnd{Arena: arena, EndsAt: endsAt})
	}
	return kept, nil
}
