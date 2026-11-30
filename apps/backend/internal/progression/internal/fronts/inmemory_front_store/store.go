//go:build testing

package inmemory_front_store

import (
	"context"
	"maps"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

type Store struct {
	mu   sync.Mutex
	kept map[accounts.AccountID]fronts.Snapshot
}

var _ fronts.Store = (*Store)(nil)

func New() *Store {
	return &Store{kept: map[accounts.AccountID]fronts.Snapshot{}}
}

func (s *Store) Fronts(_ context.Context, asked []accounts.AccountID) ([]fronts.Front, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	read := make([]fronts.Front, 0, len(asked))
	for _, account := range asked {
		kept := s.keptLocked(account)
		kept.Counted, kept.Forgotten = map[fronts.Part]time.Time{}, cpcolls.NewSet[fronts.Position]()
		read = append(read, kept.Restore())
	}
	return read, nil
}

func (s *Store) Record(_ context.Context, account accounts.AccountID, change fronts.Change) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	kept := s.keptLocked(account)
	read := kept
	read.Counted = map[fronts.Part]time.Time{}
	for _, part := range change.Parts() {
		if at, ok := kept.Counted[part]; ok {
			read.Counted[part] = at
		}
	}
	read.Forgotten = cpcolls.NewSet[fronts.Position]()
	for _, position := range change.Positions() {
		if kept.Forgotten.Contains(position) {
			read.Forgotten.Add(position)
		}
	}

	changed, err := change.Of(read.Restore())
	if err != nil {
		return err //nolint:wrapcheck // the rule's own sentence.
	}
	next := changed.TakeSnapshot()
	counted := maps.Clone(kept.Counted)
	maps.Copy(counted, next.Counted)
	maps.DeleteFunc(counted, func(_ fronts.Part, at time.Time) bool { return at.Before(next.Settled) })
	next.Counted = counted
	forgotten := cpcolls.NewSet[fronts.Position]()
	forgotten.AddSet(kept.Forgotten)
	forgotten.AddSet(next.Forgotten)
	next.Forgotten = forgotten
	s.kept[account] = next
	return nil
}

func (s *Store) Forget(_ context.Context, account accounts.AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.kept, account)
	return nil
}

func (s *Store) keptLocked(account accounts.AccountID) fronts.Snapshot {
	kept, ok := s.kept[account]
	if !ok {
		return fronts.NewFront(account).TakeSnapshot()
	}
	return kept
}
