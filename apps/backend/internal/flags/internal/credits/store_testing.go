//go:build testing

package credits

import (
	"context"
	"fmt"
	"sync"
)

var _ Store = (*MemoryStore)(nil)

type MemoryStore struct {
	mu   sync.Mutex
	rows map[CreditID]Snapshot
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{rows: map[CreditID]Snapshot{}}
}

func (m *MemoryStore) Credit(_ context.Context, id CreditID) (Credit, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.rows[id]
	if !ok {
		return Credit{}, fmt.Errorf("%w: %s", ErrUnknownCredit, id)
	}
	return row.Restore()
}

func (m *MemoryStore) Save(_ context.Context, credit Credit) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows[credit.id] = credit.TakeSnapshot()
	return nil
}

// Kept is the credit as kept, and whether one is.
func (m *MemoryStore) Kept(id CreditID) (Snapshot, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.rows[id]
	return row, ok
}
