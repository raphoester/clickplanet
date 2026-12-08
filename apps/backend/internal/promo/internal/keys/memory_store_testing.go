//go:build testing

package keys

import (
	"context"
	"sync"
	"time"
)

type MemoryStore struct {
	mu   sync.Mutex
	keys map[AccountID]Key
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{keys: map[AccountID]Key{}}
}

// What the mails will draw: a test hands the account its key.
func (s *MemoryStore) Keep(account AccountID, key Key) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys[account] = key
}

func (s *MemoryStore) AccountOf(_ context.Context, key Key) (AccountID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for account, held := range s.keys {
		if held == key {
			return account, nil
		}
	}
	return AccountID{}, ErrUnknownKey
}

func (s *MemoryStore) Forget(_ context.Context, account AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.keys, account)
	return nil
}

func (s *MemoryStore) KeyOf(account AccountID) (Key, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key, held := s.keys[account]
	return key, held
}

func (s *MemoryStore) Drawn(_ context.Context, account AccountID, key Key, _ time.Time) (Key, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if held, ok := s.keys[account]; ok {
		return held, nil
	}
	s.keys[account] = key
	return key, nil
}
