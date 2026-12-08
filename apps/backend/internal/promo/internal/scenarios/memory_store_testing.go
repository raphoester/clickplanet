//go:build testing

package scenarios

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"
)

type MemoryStore struct {
	mu   sync.Mutex
	kept map[Name]Snapshot
}

func NewMemoryStore(kept ...Snapshot) *MemoryStore {
	store := &MemoryStore{kept: map[Name]Snapshot{}}
	for _, snapshot := range kept {
		store.kept[snapshot.Name] = snapshot
	}
	return store
}

var _ Store = (*MemoryStore)(nil)

func (s *MemoryStore) All(context.Context) ([]Scenario, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]Scenario, 0, len(s.kept))
	for _, name := range slices.Sorted(maps.Keys(s.kept)) {
		all = append(all, Restored(s.kept[name]))
	}
	return all, nil
}

func (s *MemoryStore) Scenario(_ context.Context, name Name) (Scenario, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, ok := s.kept[name]
	if !ok {
		return Scenario{}, fmt.Errorf("%w: %q", ErrUnknownScenario, name)
	}
	return Restored(kept), nil
}

func (s *MemoryStore) Save(_ context.Context, scenario Scenario, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kept[scenario.Name()] = scenario.TakeSnapshot()
	return nil
}
