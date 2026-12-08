package postgres_grant_store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

func (s *Store) Record(ctx context.Context, grant charges.GrantID, at time.Time) (bool, int, error) {
	tx := s.db.On(ctx)
	written, err := tx.ExecContext(ctx, `
		INSERT INTO charge_grants (grant_id, granted_at, kept) VALUES ($1, $2, 0) ON CONFLICT (grant_id) DO NOTHING
	`, uuid.UUID(grant), at)
	if err != nil {
		return false, 0, fmt.Errorf("failed to record grant %s: %w", grant, err)
	}
	rows, err := written.RowsAffected()
	if err != nil {
		return false, 0, fmt.Errorf("failed to read whether grant %s was recorded: %w", grant, err)
	}
	if rows == 1 {
		return true, 0, nil
	}

	var kept int
	if err := tx.QueryRowContext(ctx, `SELECT kept FROM charge_grants WHERE grant_id = $1`, uuid.UUID(grant)).
		Scan(&kept); err != nil {
		return false, 0, fmt.Errorf("failed to read what grant %s kept: %w", grant, err)
	}
	return false, kept, nil
}

func (s *Store) Settle(ctx context.Context, grant charges.GrantID, kept int) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `UPDATE charge_grants SET kept = $2 WHERE grant_id = $1`,
		uuid.UUID(grant), kept); err != nil {
		return fmt.Errorf("failed to write what grant %s kept: %w", grant, err)
	}
	return nil
}
