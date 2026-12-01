//go:build testing

package moves

import (
	"context"
	"sort"
	"sync"
)

var _ Store = (*MemoryStore)(nil)

type MemoryStore struct {
	mu   sync.Mutex
	rows map[key]Snapshot
}

type key struct {
	account AccountID
	flag    string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{rows: map[key]Snapshot{}}
}

func (m *MemoryStore) Change(_ context.Context, account AccountID, flag string, change func(Offer) (Offer, error)) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	before, err := m.rows[key{account: account, flag: flag}].Restore()
	if err != nil {
		return err
	}
	after, err := change(before)
	if err != nil {
		return err
	}
	if kept := after.TakeSnapshot(); kept.State != "" {
		m.rows[key{account: account, flag: flag}] = kept
	}
	return nil
}

func (m *MemoryStore) Waiting(_ context.Context, account AccountID) (Offer, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var waiting []Snapshot
	for k, row := range m.rows {
		if k.account == account && row.State == Waiting {
			waiting = append(waiting, row)
		}
	}
	if len(waiting) == 0 {
		return Offer{}, ErrNoOffer
	}
	sort.Slice(waiting, func(i, j int) bool { return waiting[i].DecidedAt.Before(waiting[j].DecidedAt) })
	return waiting[0].Restore()
}

func (m *MemoryStore) Kept(account AccountID, flag string) Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.rows[key{account: account, flag: flag}]
}

// RecordedTeller keeps what each account's pages were told: the flag offered, or "" once answered.
type RecordedTeller struct {
	mu   sync.Mutex
	told []Told
}

type Told struct {
	Account AccountID
	Flag    string
	Tiles   int
}

var _ Teller = (*RecordedTeller)(nil)

func (r *RecordedTeller) Offered(account AccountID, flag string, tiles int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.told = append(r.told, Told{Account: account, Flag: flag, Tiles: tiles})
}

func (r *RecordedTeller) Answered(account AccountID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.told = append(r.told, Told{Account: account})
}

func (r *RecordedTeller) Told() []Told {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Told(nil), r.told...)
}
