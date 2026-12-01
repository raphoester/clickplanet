//go:build testing

package inmemory_wallet_store

import (
	"context"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

type Store struct {
	mu      sync.Mutex
	wallets map[wallets.AccountID]wallets.Snapshot
	ledger  map[wallets.EntryID]wallets.Entry
}

var _ wallets.Store = (*Store)(nil)

func New() *Store {
	return &Store{wallets: map[wallets.AccountID]wallets.Snapshot{}, ledger: map[wallets.EntryID]wallets.Entry{}}
}

func (s *Store) Wallet(_ context.Context, account wallets.AccountID) (wallets.Wallet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	kept, held := s.wallets[account]
	if !held {
		return wallets.New(account), nil
	}
	return kept.Restore(), nil
}

func (s *Store) Save(_ context.Context, wallet wallets.Wallet, entries ...wallets.Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, entry := range entries {
		if _, kept := s.ledger[entry.ID]; kept {
			return wallets.ErrEntryKept
		}
	}
	for _, entry := range entries {
		s.ledger[entry.ID] = entry
	}
	snapshot := wallet.TakeSnapshot()
	s.wallets[snapshot.Account] = snapshot
	return nil
}

func (s *Store) Forget(_ context.Context, account wallets.AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.wallets, account)
	for id, entry := range s.ledger {
		if entry.Account == account {
			delete(s.ledger, id)
		}
	}
	return nil
}

func (s *Store) Entries() []wallets.Entry {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries := make([]wallets.Entry, 0, len(s.ledger))
	for _, entry := range s.ledger {
		entries = append(entries, entry)
	}
	return entries
}
