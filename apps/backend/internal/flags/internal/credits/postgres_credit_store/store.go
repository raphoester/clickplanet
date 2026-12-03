package postgres_credit_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// "crdt": the flags module's advisory locks are its own, by schema; this one names a credit, kept or not yet.
const creditLock = 0x63726474

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ credits.Store = (*Store)(nil)

func (s *Store) Credit(ctx context.Context, id credits.CreditID) (credits.Credit, error) {
	tx := s.db.On(ctx)
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, creditLock, id.String()); err != nil {
		return credits.Credit{}, fmt.Errorf("failed to lock the credit: %w", err)
	}
	kept := credits.Snapshot{ID: id}
	var account uuid.UUID
	var period, source string
	var usedAt sql.NullTime
	err := tx.QueryRowContext(ctx, `
		SELECT account_id, period, source, granted_at, used_at FROM credits WHERE id = $1
	`, id.String()).Scan(&account, &period, &source, &kept.GrantedAt, &usedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return credits.Credit{}, fmt.Errorf("%w: %s", credits.ErrUnknownCredit, id)
	}
	if err != nil {
		return credits.Credit{}, fmt.Errorf("failed to read the credit %s: %w", id, err)
	}
	kept.Account, kept.Period, kept.Source = catalog.AccountID(account), grants.Period(period), credits.Source(source)
	kept.GrantedAt = kept.GrantedAt.UTC()
	if usedAt.Valid {
		kept.Used, kept.UsedAt = true, usedAt.Time.UTC()
	}
	credit, err := kept.Restore()
	if err != nil {
		return credits.Credit{}, fmt.Errorf("failed to restore a credit kept: %w", err)
	}
	return credit, nil
}

func (s *Store) Save(ctx context.Context, credit credits.Credit) error {
	kept := credit.TakeSnapshot()
	usedAt := sql.NullTime{Time: kept.UsedAt.UTC(), Valid: kept.Used}
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO credits (id, account_id, period, source, granted_at, used_at) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET used_at = EXCLUDED.used_at
	`, kept.ID.String(), uuid.UUID(kept.Account), string(kept.Period), string(kept.Source), kept.GrantedAt.UTC(),
		usedAt); err != nil {
		return fmt.Errorf("failed to keep the credit %s: %w", kept.ID, err)
	}
	return nil
}
