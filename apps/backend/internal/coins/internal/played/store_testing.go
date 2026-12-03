//go:build testing

package played

import (
	"context"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var _ Store = (*MemoryStore)(nil)

type MemoryStore struct {
	mu   sync.Mutex
	rows map[wallets.AccountID]Snapshot
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{rows: map[wallets.AccountID]Snapshot{}}
}

func (m *MemoryStore) Days(_ context.Context, account wallets.AccountID) (Days, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.rows[account]
	if !ok {
		return None(account), nil
	}
	return row.Restore(), nil
}

func (m *MemoryStore) DaysPlayed(_ context.Context, account wallets.AccountID) (uint64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rows[account].Days, nil
}

func (m *MemoryStore) Save(_ context.Context, days Days) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows[days.account] = days.TakeSnapshot()
	return nil
}

func (m *MemoryStore) Forget(_ context.Context, account wallets.AccountID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.rows, account)
	return nil
}
