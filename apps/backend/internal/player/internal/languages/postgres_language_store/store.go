package postgres_language_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

const languageLock = 0x6c616e67

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ languages.Store = (*Store)(nil)

func (s *Store) Change(ctx context.Context, account players.AccountID, change func(languages.Language) languages.Language) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, languageLock, account.String()); err != nil {
			return fmt.Errorf("failed to lock the language: %w", err)
		}

		before, err := keptOf(ctx, tx, account)
		if err != nil {
			return err
		}
		after := change(before).TakeSnapshot()
		if after == before.TakeSnapshot() {
			return nil
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO languages (account_id, language, picked, told_at) VALUES ($1, $2::language_tag, $3, $4)
			ON CONFLICT (account_id) DO UPDATE
			SET language = EXCLUDED.language, picked = EXCLUDED.picked, told_at = EXCLUDED.told_at
		`, uuid.UUID(account), string(after.Tag), after.Picked, after.ToldAt.UTC()); err != nil {
			return fmt.Errorf("failed to write the language: %w", err)
		}
		return nil
	})
}

func (s *Store) Forget(ctx context.Context, account players.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM languages WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the language: %w", err)
	}
	return nil
}

func keptOf(ctx context.Context, db cppg.Querier, account players.AccountID) (languages.Language, error) {
	var kept languages.Snapshot
	err := db.QueryRowContext(ctx, `SELECT language::text, picked, told_at FROM languages WHERE account_id = $1`,
		uuid.UUID(account)).Scan(&kept.Tag, &kept.Picked, &kept.ToldAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return languages.Language{}, nil
	case err != nil:
		return languages.Language{}, fmt.Errorf("failed to read the language: %w", err)
	}
	kept.ToldAt = kept.ToldAt.UTC()
	language, err := kept.Restore()
	if err != nil {
		return languages.Language{}, fmt.Errorf("failed to read the language: %w", err)
	}
	return language, nil
}
