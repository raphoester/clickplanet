package postgres_played_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// "days": the coins' advisory locks are their own, by schema; this one names an account's days played.
const daysLock = 0x64617973

var _ played.Store = (*Store)(nil)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

func (s *Store) Days(ctx context.Context, account wallets.AccountID) (played.Days, error) {
	tx := s.db.On(ctx)
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, daysLock,
		uuid.UUID(account).String()); err != nil {
		return played.Days{}, fmt.Errorf("failed to lock the days played: %w", err)
	}
	kept := played.Snapshot{Account: account}
	err := tx.QueryRowContext(ctx, `SELECT days, decided_at FROM days_played WHERE account_id = $1`,
		uuid.UUID(account)).Scan(&kept.Days, &kept.DecidedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return played.None(account), nil
	}
	if err != nil {
		return played.Days{}, fmt.Errorf("failed to read the days played: %w", err)
	}
	kept.DecidedAt = kept.DecidedAt.UTC()
	return kept.Restore(), nil
}

func (s *Store) DaysPlayed(ctx context.Context, account wallets.AccountID) (uint64, error) {
	var days uint64
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT days FROM days_played WHERE account_id = $1`,
		uuid.UUID(account)).Scan(&days)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to read the days played: %w", err)
	}
	return days, nil
}

func (s *Store) Save(ctx context.Context, days played.Days) error {
	kept := days.TakeSnapshot()
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO days_played (account_id, days, decided_at) VALUES ($1, $2, $3)
		ON CONFLICT (account_id) DO UPDATE SET days = EXCLUDED.days, decided_at = EXCLUDED.decided_at
	`, uuid.UUID(kept.Account), kept.Days, kept.DecidedAt.UTC()); err != nil {
		return fmt.Errorf("failed to keep the days played: %w", err)
	}
	return nil
}

func (s *Store) Forget(ctx context.Context, account wallets.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM days_played WHERE account_id = $1`,
		uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the days played: %w", err)
	}
	return nil
}
