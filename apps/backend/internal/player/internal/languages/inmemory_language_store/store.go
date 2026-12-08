//go:build testing

package inmemory_language_store

import (
	"context"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
)

type Store struct {
	mu   sync.Mutex
	kept map[players.AccountID]languages.Language
}

var _ languages.Store = (*Store)(nil)

func New() *Store {
	return &Store{kept: map[players.AccountID]languages.Language{}}
}

func (s *Store) Change(_ context.Context, account players.AccountID, change func(languages.Language) languages.Language) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kept[account] = change(s.kept[account])
	return nil
}

func (s *Store) Forget(_ context.Context, account players.AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.kept, account)
	return nil
}

func (s *Store) Kept(account players.AccountID) languages.Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.kept[account].TakeSnapshot()
}
