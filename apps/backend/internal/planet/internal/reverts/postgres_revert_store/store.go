package postgres_revert_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ reverts.Store = (*Store)(nil)

func (s *Store) Add(ctx context.Context, revert reverts.Revert) error {
	kept := revert.TakeSnapshot()
	kind, caller := keyOf(kept.Caller)
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO reverts (id, kind, caller, dry_run, operator_id, client, state, asked_at, changed_at,
			touched, held, restored, shields)
		VALUES ($1, $2::caller_kind, $3, $4, $5, $6, $7::revert_state, $8, $9, $10, $11, $12, $13)
	`, uuid.UUID(kept.ID), kind, caller, kept.DryRun, operator(kept.By.Account()), kept.By.Client(), string(kept.State),
		kept.AskedAt.UTC(), kept.ChangedAt.UTC(),
		kept.Counts.Touched, kept.Counts.Held, kept.Counts.Restored, kept.Counts.Shields); err != nil {
		return fmt.Errorf("failed to keep the revert %s: %w", kept.ID, err)
	}
	return nil
}

func (s *Store) Change(ctx context.Context, id reverts.ID, change func(reverts.Revert) (reverts.Revert, error)) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the steps name what failed.
		tx := s.db.On(ctx)
		before, err := scan(tx.QueryRowContext(ctx, `
			SELECT id, kind::text, caller, dry_run, operator_id, client, state::text, asked_at, changed_at,
				touched, held, restored, shields
			FROM reverts WHERE id = $1 FOR UPDATE
		`, uuid.UUID(id)))
		if err != nil {
			return err
		}
		after, err := change(before)
		if err != nil {
			return err
		}
		kept := after.TakeSnapshot()
		if _, err := tx.ExecContext(ctx, `
			UPDATE reverts SET state = $2::revert_state, changed_at = $3, touched = $4, held = $5, restored = $6, shields = $7
			WHERE id = $1
		`, uuid.UUID(id), string(kept.State), kept.ChangedAt.UTC(),
			kept.Counts.Touched, kept.Counts.Held, kept.Counts.Restored, kept.Counts.Shields); err != nil {
			return fmt.Errorf("failed to keep the revert %s: %w", id, err)
		}
		return nil
	})
}

func (s *Store) Next(ctx context.Context) (reverts.ID, bool, error) {
	var id uuid.UUID
	err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT id FROM reverts WHERE state IN ('waiting', 'running') ORDER BY asked_at, id LIMIT 1
	`).Scan(&id)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return reverts.ID{}, false, nil
	case err != nil:
		return reverts.ID{}, false, fmt.Errorf("failed to read the next revert: %w", err)
	}
	return reverts.ID(id), true, nil
}

func (s *Store) Forget(ctx context.Context, account reverts.AccountID) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // each statement names what failed.
		tx := s.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `
			UPDATE reverts SET caller = NULL WHERE kind = 'account' AND caller = $1
		`, account.String()); err != nil {
			return fmt.Errorf("failed to take an account off its reverts: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE reverts SET operator_id = NULL WHERE operator_id = $1
		`, uuid.UUID(account)); err != nil {
			return fmt.Errorf("failed to take an operator off the reverts it asked: %w", err)
		}
		return nil
	})
}

func (s *Store) Blank(ctx context.Context, before time.Time) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		UPDATE reverts SET caller = NULL
		WHERE kind = 'scope' AND caller IS NOT NULL AND state NOT IN ('waiting', 'running') AND asked_at < $1
	`, before.UTC()); err != nil {
		return fmt.Errorf("failed to blank the addresses of the reverts: %w", err)
	}
	return nil
}

func scan(row *sql.Row) (reverts.Revert, error) {
	var (
		id       uuid.UUID
		kind     string
		caller   sql.NullString
		by       uuid.NullUUID
		client   string
		state    string
		kept     reverts.Snapshot
		counts   reverts.Counts
		asked    time.Time
		changed  time.Time
		reverted ledger.Caller
	)
	err := row.Scan(&id, &kind, &caller, &kept.DryRun, &by, &client, &state, &asked, &changed,
		&counts.Touched, &counts.Held, &counts.Restored, &counts.Shields)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return reverts.Revert{}, reverts.ErrNoRevert
	case err != nil:
		return reverts.Revert{}, fmt.Errorf("failed to read the revert: %w", err)
	}
	if caller.Valid {
		if reverted, err = callerOf(kind, caller.String); err != nil {
			return reverts.Revert{}, err
		}
	}
	kept.ID, kept.Caller, kept.State, kept.Counts = reverts.ID(id), reverted, reverts.State(state), counts
	kept.By = reverts.OperatorOf(cpsession.AccountID(by.UUID), client)
	kept.AskedAt, kept.ChangedAt = asked.UTC(), changed.UTC()
	return kept.Restore() //nolint:wrapcheck // the snapshot names it.
}

func keyOf(caller ledger.Caller) (string, string) {
	if caller.Account != "" {
		return "account", caller.Account
	}
	return "scope", caller.Scope
}

func callerOf(kind, key string) (ledger.Caller, error) {
	switch kind {
	case "account":
		return ledger.Caller{Account: key}, nil
	case "scope":
		return ledger.Caller{Scope: key}, nil
	}
	return ledger.Caller{}, fmt.Errorf("a revert of an unknown kind %q", kind)
}

func operator(account reverts.AccountID) uuid.NullUUID {
	if account == cpsession.NoAccount {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: uuid.UUID(account), Valid: true}
}
