//go:build testing

package mailings

import (
	"context"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
)

// KeptMailing is a mailing as the memory store keeps it, for a test to read.
type KeptMailing struct {
	Snapshot
	Outcome   Outcome
	ClickedAt time.Time
}

type MemoryStore struct {
	mu   sync.Mutex
	kept []KeptMailing
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{}
}

var _ Store = (*MemoryStore)(nil)

func (s *MemoryStore) Keep(_ context.Context, mailing Mailing) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot := mailing.TakeSnapshot()
	for _, kept := range s.kept {
		if kept.Sequence == snapshot.Sequence && kept.Step == snapshot.Step {
			return false, nil
		}
	}
	s.kept = append(s.kept, KeptMailing{Snapshot: snapshot, Outcome: Kept})
	return true, nil
}

func (s *MemoryStore) Settle(_ context.Context, id MailID, outcome Outcome) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.kept {
		if s.kept[i].ID == id {
			s.kept[i].Outcome = outcome
		}
	}
	return nil
}

func (s *MemoryStore) Click(_ context.Context, id MailID, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.kept {
		if s.kept[i].ID == id && s.kept[i].ClickedAt.IsZero() {
			s.kept[i].ClickedAt = at
		}
	}
	return nil
}

func (s *MemoryStore) LatestSince(_ context.Context, since time.Time) (map[AccountID]time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	latest := map[AccountID]time.Time{}
	for _, kept := range s.kept {
		if !kept.KeptAt.Before(since) && kept.KeptAt.After(latest[kept.Account]) {
			latest[kept.Account] = kept.KeptAt
		}
	}
	return latest, nil
}

func (s *MemoryStore) LatestByEntry(context.Context) (map[sequences.Entry]time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	latest := map[sequences.Entry]time.Time{}
	for _, kept := range s.kept {
		entry := sequences.Entry{Account: kept.Account, Scenario: kept.Scenario}
		if kept.KeptAt.After(latest[entry]) {
			latest[entry] = kept.KeptAt
		}
	}
	return latest, nil
}

func (s *MemoryStore) Forget(_ context.Context, account AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.kept[:0]
	for _, mailing := range s.kept {
		if mailing.Account != account {
			kept = append(kept, mailing)
		}
	}
	s.kept = kept
	return nil
}

// Kept is every mailing kept, in the order it was.
func (s *MemoryStore) Kept() []KeptMailing {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]KeptMailing(nil), s.kept...)
}
