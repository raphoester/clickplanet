//go:build testing

package inmemory_mission_store

import (
	"bytes"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
)

type account struct {
	missions []missions.DrawnSnapshot
	counted  missions.Counted
}

type Store struct {
	mu       sync.Mutex
	accounts map[missions.AccountID]*account
}

var _ missions.Store = (*Store)(nil)

func New() *Store {
	return &Store{accounts: map[missions.AccountID]*account{}}
}

func (s *Store) kept(id missions.AccountID) *account {
	if s.accounts[id] == nil {
		s.accounts[id] = &account{}
	}
	return s.accounts[id]
}

func (s *Store) slate(id missions.AccountID, since time.Time) (missions.Slate, error) {
	kept := s.kept(id)
	snapshot := missions.SlateSnapshot{Counted: kept.counted}
	for _, each := range kept.missions {
		snapshot.Last = max(snapshot.Last, each.Number)
		if !each.DrawnAt.Before(since) {
			snapshot.Missions = append(snapshot.Missions, each)
		}
	}
	return missions.SlateOf(snapshot) //nolint:wrapcheck // the domain named it.
}

func (s *Store) Slate(_ context.Context, id missions.AccountID, since time.Time) (missions.Slate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.slate(id, since)
}

func (s *Store) Keep(_ context.Context, id missions.AccountID, drawn missions.DrawnSnapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	kept := s.kept(id)
	if slices.ContainsFunc(kept.missions, func(each missions.DrawnSnapshot) bool { return each.Number == drawn.Number }) {
		return nil
	}
	kept.missions = append(kept.missions, drawn)
	slices.SortFunc(kept.missions, func(a, b missions.DrawnSnapshot) int { return a.Number - b.Number })
	return nil
}

func (s *Store) ChangeSlate(_ context.Context, id missions.AccountID, since time.Time, change func(missions.Slate) missions.Slate) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, err := s.slate(id, since)
	if err != nil {
		return err
	}
	after := change(current).Snapshot()
	kept := s.kept(id)
	kept.counted = after.Counted
	for _, changed := range after.Missions {
		for n, each := range kept.missions {
			if each.Number == changed.Number {
				kept.missions[n] = changed
			}
		}
	}
	return nil
}

func (s *Store) PaidInAll(_ context.Context, id missions.AccountID) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var paid uint64
	for _, each := range s.kept(id).missions {
		if each.Paid {
			paid++
		}
	}
	return paid, nil
}

func (s *Store) DoneBy(_ context.Context, id missions.AccountID) (missions.Done, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.doneBy(id), nil
}

func (s *Store) doneBy(id missions.AccountID) missions.Done {
	done := missions.NothingDone()
	for _, each := range s.kept(id).missions {
		if !each.DoneAt.IsZero() {
			done = done.With(each.Mission)
		}
	}
	return done
}

func (s *Store) DoneAfter(_ context.Context, after missions.AccountID, limit int) ([]missions.AccountDone, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var page []missions.AccountDone
	for id := range s.accounts {
		if bytes.Compare(id[:], after[:]) <= 0 {
			continue
		}
		if done := s.doneBy(id); done.InAll > 0 {
			page = append(page, missions.AccountDone{Account: id, Done: done})
		}
	}
	slices.SortFunc(page, func(a, b missions.AccountDone) int { return bytes.Compare(a.Account[:], b.Account[:]) })
	if len(page) > limit {
		page = page[:limit]
	}
	return page, nil
}

func (s *Store) DeleteAccount(_ context.Context, id missions.AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.accounts, id)
	return nil
}
