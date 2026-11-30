//go:build testing

package submissions

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
)

var _ Store = (*MemoryStore)(nil)

type MemoryStore struct {
	mu   sync.Mutex
	rows map[SubmissionID]Snapshot
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{rows: map[SubmissionID]Snapshot{}}
}

func (m *MemoryStore) Seed(rows ...Snapshot) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, row := range rows {
		m.rows[row.ID] = row
	}
}

func (m *MemoryStore) Kept() []Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sorted(func(Snapshot) bool { return true })
}

func (m *MemoryStore) sorted(keep func(Snapshot) bool) []Snapshot {
	var rows []Snapshot
	for _, row := range m.rows {
		if keep(row) {
			rows = append(rows, row)
		}
	}
	slices.SortFunc(rows, func(a, b Snapshot) int {
		if c := b.SubmittedAt.Compare(a.SubmittedAt); c != 0 {
			return c
		}
		return slices.Compare(a.ID[:], b.ID[:])
	})
	return rows
}

func (m *MemoryStore) Submission(_ context.Context, id SubmissionID) (Submission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.rows[id]
	if !ok {
		return Submission{}, fmt.Errorf("%s: %w", id, ErrUnknownSubmission)
	}
	return row.Restore()
}

func (m *MemoryStore) Founded(_ context.Context, account catalog.AccountID) ([]Submission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return restored(m.sorted(func(row Snapshot) bool { return row.Account == account }))
}

func (m *MemoryStore) Opened(_ context.Context, flag catalog.FlagID) ([]Submission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return restored(m.sorted(func(row Snapshot) bool { return row.State == Opened && row.Flag == flag }))
}

func (m *MemoryStore) RejectedHeld(context.Context) ([]Submission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return restored(m.sorted(func(row Snapshot) bool { return row.State == Rejected && row.Held }))
}

func (m *MemoryStore) Reserved(_ context.Context, after time.Time) ([]catalog.Name, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var approved []Snapshot
	for _, row := range m.rows {
		if row.State == Approved && row.DecidedAt.After(after) {
			approved = append(approved, row)
		}
	}
	slices.SortFunc(approved, func(a, b Snapshot) int {
		if c := a.DecidedAt.Compare(b.DecidedAt); c != 0 {
			return c
		}
		return slices.Compare(a.ID[:], b.ID[:])
	})
	reserved := make([]catalog.Name, 0, len(approved))
	for _, row := range approved {
		reserved = append(reserved, row.Name)
	}
	return reserved, nil
}

func restored(rows []Snapshot) ([]Submission, error) {
	submissions := make([]Submission, 0, len(rows))
	for _, row := range rows {
		submission, err := row.Restore()
		if err != nil {
			return nil, err
		}
		submissions = append(submissions, submission)
	}
	return submissions, nil
}

func (m *MemoryStore) Save(_ context.Context, submissions ...Submission) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, submission := range submissions {
		row := submission.TakeSnapshot()
		m.rows[row.ID] = row
	}
	return nil
}

func (m *MemoryStore) DeleteWaiting(_ context.Context, id SubmissionID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rows[id].State != Waiting {
		return fmt.Errorf("%w: %s", ErrNotWaiting, id)
	}
	delete(m.rows, id)
	return nil
}

// Sequence draws 00000000-0000-0000-0000-000000000001, then 2, and so on.
type Sequence struct {
	mu   sync.Mutex
	next byte
}

func (s *Sequence) NewID() (SubmissionID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	return SubmissionID{15: s.next}, nil
}
