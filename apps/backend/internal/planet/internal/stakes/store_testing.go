//go:build testing

package stakes

import (
	"context"
	"maps"
	"slices"
	"sync"
)

var _ Store = (*MemoryStore)(nil)

type MemoryStore struct {
	mu   sync.Mutex
	rows map[ID]Snapshot
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{rows: map[ID]Snapshot{}}
}

func (m *MemoryStore) Stake(_ context.Context, id ID) (Stake, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	kept, ok := m.rows[id]
	if !ok {
		return Stake{}, false, nil
	}
	stake, err := kept.Restore()
	return stake, true, err
}

func (m *MemoryStore) Open(_ context.Context) ([]Stake, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var open []Stake
	for _, id := range slices.SortedFunc(maps.Keys(m.rows), compareIDs) {
		if m.rows[id].State == Open {
			stake, err := m.rows[id].Restore()
			if err != nil {
				return nil, err
			}
			open = append(open, stake)
		}
	}
	return open, nil
}

func (m *MemoryStore) Save(_ context.Context, stakes ...Stake) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, stake := range stakes {
		kept := stake.TakeSnapshot()
		for _, bet := range m.rows[kept.ID].Bets {
			if _, placed := stake.Kept(bet.Account); !placed {
				kept.Bets = append(kept.Bets, bet)
			}
		}
		m.rows[kept.ID] = kept
	}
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
