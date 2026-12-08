package postgres_optout_store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

// A second no keeps the time of the first.
func (s *Store) Keep(ctx context.Context, account optouts.AccountID, at time.Time) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO optouts (account_id, opted_out_at) VALUES ($1, $2) ON CONFLICT (account_id) DO NOTHING
	`, uuid.UUID(account), at.UTC()); err != nil {
		return fmt.Errorf("failed to keep the account out of the marketing emails: %w", err)
	}
	return nil
}

// All is every account that said no.
func (s *Store) All(ctx context.Context) ([]optouts.AccountID, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT account_id FROM optouts`)
	if err != nil {
		return nil, fmt.Errorf("failed to read the accounts out of the marketing emails: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var all []optouts.AccountID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("failed to read an account out of the marketing emails: %w", err)
		}
		all = append(all, optouts.AccountID(id))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the accounts out of the marketing emails: %w", err)
	}
	return all, nil
}

func (s *Store) Forget(ctx context.Context, account optouts.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM optouts WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the account's no to the marketing emails: %w", err)
	}
	return nil
}
