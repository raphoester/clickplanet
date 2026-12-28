//go:build testing

package purchases

import (
	"context"
	"fmt"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

type MemoryStore struct {
	mu   sync.Mutex
	kept map[ID]Snapshot
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{kept: map[ID]Snapshot{}}
}

func (s *MemoryStore) Purchase(_ context.Context, id ID) (Purchase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, found := s.kept[id]
	if !found {
		return Purchase{}, fmt.Errorf("%w: %s", ErrNoPurchase, id)
	}
	return kept.Restore(), nil
}

func (s *MemoryStore) Storage(_ context.Context, account wallets.AccountID, item offers.Item) (Storage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var storage Storage
	for _, p := range s.kept {
		if p.Account == account && p.Offer.Item == item && p.Refunded < p.Offer.Price {
			storage.Level = max(storage.Level, p.Kept)
			storage.Pending = storage.Pending || !p.Delivered
		}
	}
	return storage, nil
}

func (s *MemoryStore) Save(_ context.Context, purchase Purchase) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kept[purchase.id] = purchase.TakeSnapshot()
	return nil
}

func (s *MemoryStore) Forget(_ context.Context, account wallets.AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, kept := range s.kept {
		if kept.Account == account {
			delete(s.kept, id)
		}
	}
	return nil
}

func (s *MemoryStore) Kept() []Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := make([]Snapshot, 0, len(s.kept))
	for _, snapshot := range s.kept {
		kept = append(kept, snapshot)
	}
	return kept
}
