//go:build testing

package flagtime

import (
	"context"
	"fmt"
	"sync"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var _ Store = (*MemoryStore)(nil)

type MemoryStore struct {
	mu   sync.Mutex
	rows map[ID]Snapshot
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{rows: map[ID]Snapshot{}}
}

func (m *MemoryStore) Purchase(_ context.Context, id ID) (Purchase, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.rows[id]
	if !ok {
		return Purchase{}, fmt.Errorf("%w: %s", ErrNoPurchase, id)
	}
	return row.Restore(), nil
}

func (m *MemoryStore) Save(_ context.Context, purchase Purchase) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows[purchase.id] = purchase.TakeSnapshot()
	return nil
}

func (m *MemoryStore) Forget(_ context.Context, account wallets.AccountID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, row := range m.rows {
		if row.Account == account {
			delete(m.rows, id)
		}
	}
	return nil
}

// Kept is every purchase kept.
func (m *MemoryStore) Kept() []Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	kept := make([]Snapshot, 0, len(m.rows))
	for _, row := range m.rows {
		kept = append(kept, row)
	}
	return kept
}

var _ SaleStore = (*FixedSale)(nil)

// FixedSale is a sale kept in memory.
type FixedSale struct {
	Kept Sale
}

func (f *FixedSale) Sale(context.Context) (Sale, error) { return f.Kept, nil }

func (f *FixedSale) Save(_ context.Context, sale Sale) error {
	f.Kept = sale
	return nil
}

// Seeded is the sale the migration seeds.
func Seeded() *coinsv1.FlagTimeSale {
	return &coinsv1.FlagTimeSale{DaysPlayed: 7, Offers: []*coinsv1.FlagTimeOffer{
		{Period: flagsv1.TimePeriod_TIME_PERIOD_WEEK, Price: 1344},
		{Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, Price: 3360},
		{Period: flagsv1.TimePeriod_TIME_PERIOD_YEAR, Price: 20160},
	}}
}

// FixedDays has every account played the same days.
type FixedDays uint64

func (d FixedDays) DaysPlayed(context.Context, wallets.AccountID) (uint64, error) {
	return uint64(d), nil
}
