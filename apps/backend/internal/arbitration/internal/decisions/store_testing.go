//go:build testing

package decisions

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type MemoryStore struct {
	mu     sync.Mutex
	starts map[Task][]time.Time
	kept   map[DecisionID]Snapshot
}

var _ Storage = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{starts: map[Task][]time.Time{}, kept: map[DecisionID]Snapshot{}}
}

func (s *MemoryStore) Save(_ context.Context, saved ...Decision) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, decision := range saved {
		s.kept[decision.snapshot.ID] = decision.TakeSnapshot()
	}
	return nil
}

func (s *MemoryStore) Decision(_ context.Context, id DecisionID) (Decision, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, found := s.kept[id]
	if !found {
		return Decision{}, fmt.Errorf("%w: %s", ErrUnknownDecision, id)
	}
	return kept.Restore()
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

func (s *MemoryStore) Reserve(_ context.Context, task Task, limit int, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	used := 0
	for _, start := range s.starts[task] {
		if start.After(at.Add(-time.Hour)) {
			used++
		}
	}
	if used >= limit {
		return ErrCapped
	}
	s.starts[task] = append(s.starts[task], at)
	return nil
}
