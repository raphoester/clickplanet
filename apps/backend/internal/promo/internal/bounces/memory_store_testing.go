//go:build testing

package bounces

import (
	"context"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

type MemoryStore struct {
	mu      sync.Mutex
	bounced map[cpmail.Address]AccountID
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{bounced: map[cpmail.Address]AccountID{}}
}

var _ Store = (*MemoryStore)(nil)

func (s *MemoryStore) Bounced(_ context.Context, address cpmail.Address) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.bounced[Of(address)]
	return ok, nil
}

func (s *MemoryStore) Keep(_ context.Context, address cpmail.Address, account AccountID, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.bounced[Of(address)]; !ok {
		s.bounced[Of(address)] = account
	}
	return nil
}

func (s *MemoryStore) Forget(_ context.Context, account AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for address, of := range s.bounced {
		if of == account {
			delete(s.bounced, address)
		}
	}
	return nil
}
