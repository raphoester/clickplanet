package postgres_key_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

func (s *Store) AccountOf(ctx context.Context, key keys.Key) (keys.AccountID, error) {
	var account uuid.UUID
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT account_id FROM keys WHERE key = $1`, string(key)).Scan(&account)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return keys.AccountID{}, keys.ErrUnknownKey
	case err != nil:
		return keys.AccountID{}, fmt.Errorf("failed to read whose unsubscribe key it is: %w", err)
	}
	return keys.AccountID(account), nil
}

func (s *Store) Forget(ctx context.Context, account keys.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM keys WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the account's unsubscribe key: %w", err)
	}
	return nil
}
