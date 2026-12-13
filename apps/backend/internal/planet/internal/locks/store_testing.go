//go:build testing

package locks

import (
	"context"
	"maps"
	"slices"
	"sync"
)

var _ Store = (*MemoryStore)(nil)

type MemoryStore struct {
	mu        sync.Mutex
	rows      map[ID]Snapshot
	transfers map[TransferID]TransferSnapshot
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{rows: map[ID]Snapshot{}, transfers: map[TransferID]TransferSnapshot{}}
}

func (m *MemoryStore) Lock(_ context.Context, id ID) (Lock, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	kept, ok := m.rows[id]
	if !ok {
		return Lock{}, false, nil
	}
	lock, err := kept.Restore()
	return lock, true, err
}

func (m *MemoryStore) Open(_ context.Context) ([]Lock, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var open []Lock
	for _, id := range slices.SortedFunc(maps.Keys(m.rows), compareIDs) {
		if !m.rows[id].Freed {
			lock, err := m.rows[id].Restore()
			if err != nil {
				return nil, err
			}
			open = append(open, lock)
		}
	}
	return open, nil
}

func (m *MemoryStore) Save(_ context.Context, locks ...Lock) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, lock := range locks {
		kept := lock.TakeSnapshot()
		m.rows[kept.ID] = kept
	}
	return nil
}

func (m *MemoryStore) Transfer(_ context.Context, id TransferID) (Transfer, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	kept, ok := m.transfers[id]
	if !ok {
		return Transfer{}, false, nil
	}
	transfer, err := kept.Restore()
	return transfer, true, err
}

func (m *MemoryStore) SaveTransfer(_ context.Context, transfer Transfer) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	kept := transfer.TakeSnapshot()
	m.transfers[kept.ID] = kept
	return nil
}

func (m *MemoryStore) Kept(id ID) Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.rows[id]
}

func compareIDs(a, b ID) int {
	switch {
	case a.String() < b.String():
		return -1
	case a.String() > b.String():
		return 1
	default:
		return 0
	}
}
