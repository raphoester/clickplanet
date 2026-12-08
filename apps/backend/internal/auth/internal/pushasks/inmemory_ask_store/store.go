//go:build testing

package inmemory_ask_store

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
)

func New() *Store {
	return &Store{}
}

type Store struct {
	mu   sync.Mutex
	kept []pushasks.Snapshot
}

var _ pushasks.Store = (*Store)(nil)

func (s *Store) Seed(snapshots ...pushasks.Snapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.kept = append(s.kept, snapshots...)
}

func (s *Store) Kept() []pushasks.Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.oldestFirst(func(pushasks.Snapshot) bool { return true })
}

func (s *Store) Save(_ context.Context, saved ...pushasks.Ask) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, ask := range saved {
		snapshot := ask.TakeSnapshot()
		s.kept = slices.DeleteFunc(s.kept, func(kept pushasks.Snapshot) bool { return kept.ID == snapshot.ID })
		s.kept = append(s.kept, snapshot)
	}
	return nil
}

func (s *Store) Of(_ context.Context, account pushasks.AccountID) (pushasks.Asked, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	found := pushasks.Asked{}
	for _, snapshot := range s.oldestFirst(func(kept pushasks.Snapshot) bool {
		return kept.Account == account && account != pushasks.AccountID{}
	}) {
		ask, err := snapshot.Restore()
		if err != nil {
			return nil, err //nolint:wrapcheck // a test store hands the rule's error on.
		}
		found = append(found, ask)
	}
	return found, nil
}

func (s *Store) oldestFirst(keep func(pushasks.Snapshot) bool) []pushasks.Snapshot {
	var picked []pushasks.Snapshot
	for _, snapshot := range s.kept {
		if keep(snapshot) {
			picked = append(picked, snapshot)
		}
	}
	slices.SortStableFunc(picked, func(a, b pushasks.Snapshot) int {
		return cmp.Or(a.At.Compare(b.At), slices.Compare(a.ID[:], b.ID[:]))
	})
	return picked
}
