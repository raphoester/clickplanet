package postgres_bounce_store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/bounces"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ bounces.Store = (*Store)(nil)

func (s *Store) Bounced(ctx context.Context, address cpmail.Address) (bool, error) {
	var bounced bool
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM bounced WHERE address = $1)`,
		string(bounces.Of(address))).Scan(&bounced); err != nil {
		return false, fmt.Errorf("failed to read whether the address bounced: %w", err)
	}
	return bounced, nil
}

func (s *Store) Keep(ctx context.Context, address cpmail.Address, account bounces.AccountID, at time.Time) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO bounced (address, account_id, bounced_at) VALUES ($1, $2, $3) ON CONFLICT (address) DO NOTHING
	`, string(bounces.Of(address)), uuid.UUID(account), at.UTC()); err != nil {
		return fmt.Errorf("failed to keep the address that bounced: %w", err)
	}
	return nil
}

func (s *Store) Forget(ctx context.Context, account bounces.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM bounced WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the addresses that bounced: %w", err)
	}
	return nil
}
