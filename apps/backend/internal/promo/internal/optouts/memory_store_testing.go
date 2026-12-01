//go:build testing

package optouts

import (
	"context"
	"sync"
	"time"
)

type MemoryStore struct {
	mu  sync.Mutex
	out map[AccountID]time.Time
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{out: map[AccountID]time.Time{}}
}

func (s *MemoryStore) Keep(_ context.Context, account AccountID, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, kept := s.out[account]; !kept {
		s.out[account] = at
	}
	return nil
}

func (s *MemoryStore) Forget(_ context.Context, account AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.out, account)
	return nil
}

// When the account said no, and whether it did.
func (s *MemoryStore) Out(account AccountID) (time.Time, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	at, out := s.out[account]
	return at, out
}

func (s *MemoryStore) All(context.Context) ([]AccountID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]AccountID, 0, len(s.out))
	for account := range s.out {
		all = append(all, account)
	}
	return all, nil
}
