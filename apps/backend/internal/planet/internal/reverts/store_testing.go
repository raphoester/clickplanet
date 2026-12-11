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

func (m *MemoryStore) Change(_ context.Context, id ID, change func(Revert) (Revert, error)) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	before, ok := m.rows[id]
	if !ok {
		return ErrNoRevert
	}
	revert, err := before.Restore()
	if err != nil {
		return err
	}
	revert, err = change(revert)
	if err != nil {
		return err
	}
	after := revert.TakeSnapshot()
	before.State, before.ChangedAt, before.Counts = after.State, after.ChangedAt, after.Counts
	m.rows[id] = before
	return nil
}

func (m *MemoryStore) Next(context.Context) (ID, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var next Snapshot
	found := false
	for _, row := range m.rows {
		if row.State != Waiting && row.State != Running {
			continue
		}
		if !found || row.AskedAt.Before(next.AskedAt) ||
			row.AskedAt.Equal(next.AskedAt) && bytes.Compare(row.ID[:], next.ID[:]) < 0 {
			next, found = row, true
		}
	}
	return next.ID, found, nil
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
