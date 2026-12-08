//go:build testing

package sequences

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"
)

type MemoryStore struct {
	mu   sync.Mutex
	kept map[SequenceID]Snapshot
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{kept: map[SequenceID]Snapshot{}}
}

var _ Store = (*MemoryStore)(nil)

func (s *MemoryStore) Running(context.Context) ([]Sequence, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var running []Sequence
	for _, kept := range s.kept {
		if kept.Ended == "" {
			running = append(running, restored(kept))
		}
	}
	slices.SortFunc(running, func(a, b Sequence) int { return cmp.Compare(a.id.String(), b.id.String()) })
	return running, nil
}

func (s *MemoryStore) LastEnded(context.Context) (map[Entry]time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	last := map[Entry]time.Time{}
	for _, kept := range s.kept {
		entry := Entry{Account: kept.Account, Scenario: kept.Scenario}
		if kept.Ended != "" && kept.EndedAt.After(last[entry]) {
			last[entry] = kept.EndedAt
		}
	}
	return last, nil
}

func (s *MemoryStore) Save(_ context.Context, sequence Sequence) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot := sequence.TakeSnapshot()
	if snapshot.Ended == "" {
		for id, kept := range s.kept {
			if id != snapshot.ID && kept.Ended == "" && kept.Account == snapshot.Account && kept.Scenario == snapshot.Scenario {
				return ErrRunning
			}
		}
	}
	s.kept[snapshot.ID] = snapshot
	return nil
}

func (s *MemoryStore) Forget(_ context.Context, account AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, kept := range s.kept {
		if kept.Account == account {
			delete(s.kept, id)
		}
	}
	return nil
}

// Kept is every sequence as kept, for a test to read.
func (s *MemoryStore) Kept() []Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]Snapshot, 0, len(s.kept))
	for _, kept := range s.kept {
		all = append(all, kept)
	}
	slices.SortFunc(all, func(a, b Snapshot) int { return cmp.Compare(a.ID.String(), b.ID.String()) })
	return all
}

func restored(snapshot Snapshot) Sequence {
	sequence, err := snapshot.Restore()
	if err != nil {
		panic(err)
	}
	return sequence
}
