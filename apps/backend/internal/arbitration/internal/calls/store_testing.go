//go:build testing

package calls

import (
	"context"
	"fmt"
	"slices"
	"sync"
)

type MemoryStore struct {
	mu   sync.Mutex
	kept map[CallID]Snapshot
}

var _ Storage = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{kept: map[CallID]Snapshot{}}
}

func (s *MemoryStore) Save(_ context.Context, saved ...Call) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, call := range saved {
		s.kept[call.snapshot.ID] = call.TakeSnapshot()
	}
	return nil
}

func (s *MemoryStore) Call(_ context.Context, id CallID) (Call, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, found := s.kept[id]
	if !found {
		return Call{}, fmt.Errorf("%w: %s", ErrUnknownCall, id)
	}
	return kept.Restore()
}

func (s *MemoryStore) CallsOf(_ context.Context, task Task, subject Subject) ([]Call, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var found []Snapshot
	for _, kept := range s.kept {
		if kept.Task == task && kept.Subject == subject {
			found = append(found, kept)
		}
	}
	slices.SortFunc(found, func(a, b Snapshot) int { return b.AskedAt.Compare(a.AskedAt) })
	restored := make([]Call, 0, len(found))
	for _, kept := range found {
		call, err := kept.Restore()
		if err != nil {
			return nil, err
		}
		restored = append(restored, call)
	}
	return restored, nil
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
