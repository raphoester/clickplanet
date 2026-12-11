package postgres_removal_store

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/removals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ removals.Storage = (*Store)(nil)

func (s *Store) Save(ctx context.Context, removal removals.Snapshot) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO removals (message_id, removed_at) VALUES ($1, $2)
		ON CONFLICT (message_id) DO UPDATE SET removed_at = $2
	`, string(removal.MessageID), removal.RemovedAt.UTC()); err != nil {
		return fmt.Errorf("failed to save a removal: %w", err)
	}
	return nil
}
