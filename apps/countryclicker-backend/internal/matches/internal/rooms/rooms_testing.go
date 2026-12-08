//go:build testing

package rooms

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"slices"
	"sync"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
)

var ErrStoreDown = errors.New("the store is down")

// MemoryStore keeps the rooms as the postgres store does: each keep's tiles over the ones before.
type MemoryStore struct {
	mu   sync.Mutex
	kept map[match.ID]match.Kept
	down bool
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{kept: map[match.ID]match.Kept{}}
}

func (s *MemoryStore) Kept(context.Context) ([]match.Kept, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := slices.Collect(maps.Values(s.kept))
	slices.SortFunc(all, func(a, b match.Kept) int { return bytes.Compare(a.ID[:], b.ID[:]) })
	return all, nil
}

func (s *MemoryStore) Keep(_ context.Context, batch Batch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.down {
		return ErrStoreDown
	}
	for _, kept := range batch.Kept {
		holds := map[ground.Tile]int{}
		for _, hold := range s.kept[kept.ID].Holds {
			holds[hold.Tile] = hold.Seat
		}
		for _, hold := range kept.Holds {
			holds[hold.Tile] = hold.Seat
		}
		kept.Holds = nil
		for _, tile := range slices.Sorted(maps.Keys(holds)) {
			kept.Holds = append(kept.Holds, match.Hold{Tile: tile, Seat: holds[tile]})
		}
		s.kept[kept.ID] = kept
	}
	for _, id := range batch.Ended {
		delete(s.kept, id)
	}
	return nil
}

func (s *MemoryStore) Fail() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.down = true
}

func (s *MemoryStore) Heal() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.down = false
}
