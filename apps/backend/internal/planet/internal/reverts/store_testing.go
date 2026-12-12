//go:build testing

package reverts

import (
	"bytes"
	"context"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

var _ Store = (*MemoryStore)(nil)

type MemoryStore struct {
	mu   sync.Mutex
	rows map[ID]Snapshot
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{rows: map[ID]Snapshot{}}
}

func (m *MemoryStore) Add(_ context.Context, revert Revert) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	kept := revert.TakeSnapshot()
	m.rows[kept.ID] = kept
	return nil
}

func (m *MemoryStore) StopRunning(_ context.Context, at time.Time) (Revert, bool, error) {
	return m.transition(Running, Stopped, at)
}

func (m *MemoryStore) ReleaseClaim(_ context.Context, at time.Time) (Revert, bool, error) {
	return m.transition(Running, Waiting, at)
}

func (m *MemoryStore) Claim(_ context.Context, at time.Time) (Revert, bool, error) {
	return m.transition(Waiting, Running, at)
}

func (m *MemoryStore) transition(from, to State, at time.Time) (Revert, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var next Snapshot
	found := false
	for _, row := range m.rows {
		if row.State != from {
			continue
		}
		if !found || row.AskedAt.Before(next.AskedAt) ||
			row.AskedAt.Equal(next.AskedAt) && bytes.Compare(row.ID[:], next.ID[:]) < 0 {
			next, found = row, true
		}
	}
	if !found {
		return Revert{}, false, nil
	}
	next.State, next.ChangedAt = to, at
	m.rows[next.ID] = next
	revert, err := next.Restore()
	return revert, true, err
}

func (m *MemoryStore) Finish(_ context.Context, result Revert) (Revert, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	after := result.TakeSnapshot()
	row, ok := m.rows[after.ID]
	if !ok {
		return Revert{}, ErrNoRevert
	}
	if row.State != Running && (row.State != after.State || row.Counts != after.Counts || !row.ChangedAt.Equal(after.ChangedAt)) {
		return Revert{}, ErrNotRunning
	}
	row.State, row.ChangedAt, row.Counts = after.State, after.ChangedAt, after.Counts
	m.rows[row.ID] = row
	return row.Restore()
}

func (m *MemoryStore) Get(_ context.Context, id ID) (Revert, error) {
	row := m.Kept(id)
	if row.State == "" {
		return Revert{}, ErrNoRevert
	}
	return row.Restore()
}

func (m *MemoryStore) Forget(_ context.Context, account AccountID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, row := range m.rows {
		if row.Caller.Account == account.String() {
			row.Caller = ledger.Caller{}
		}
		if row.By.Account() == account {
			row.By = OperatorOf(cpsession.NoAccount, row.By.Client())
		}
		m.rows[id] = row
	}
	return nil
}

func (m *MemoryStore) Blank(_ context.Context, before time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, row := range m.rows {
		if row.Caller.Scope != "" && row.State != Waiting && row.State != Running && row.AskedAt.Before(before) {
			row.Caller = ledger.Caller{}
			m.rows[id] = row
		}
	}
	return nil
}

// Kept is the revert as the store keeps it: the zero Snapshot for none.
func (m *MemoryStore) Kept(id ID) Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.rows[id]
}
