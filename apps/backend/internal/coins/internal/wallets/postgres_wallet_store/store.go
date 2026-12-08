package postgres_wallet_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ wallets.Store = (*Store)(nil)

func (s *Store) Wallet(ctx context.Context, account wallets.AccountID) (wallets.Wallet, error) {
	tx := s.db.On(ctx)
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('coins:' || $1::text, 0))`,
		uuid.UUID(account)); err != nil {
		return wallets.Wallet{}, fmt.Errorf("failed to lock the wallet: %w", err)
	}

	kept := wallets.Snapshot{Account: account, Paid: map[rates.Kind]uint64{}}
	var balance int64
	err := tx.QueryRowContext(ctx, `SELECT balance FROM wallets WHERE account_id = $1`, uuid.UUID(account)).Scan(&balance)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return wallets.Wallet{}, fmt.Errorf("failed to read the wallet: %w", err)
	}
	kept.Balance = uint64(balance) //nolint:gosec // a bigint column with a CHECK (>= 0).

	rows, err := tx.QueryContext(ctx, `SELECT kind, goals FROM paid_goals WHERE account_id = $1`, uuid.UUID(account))
	if err != nil {
		return wallets.Wallet{}, fmt.Errorf("failed to read the goals paid: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			kind  string
			goals int64
		)
		if err := rows.Scan(&kind, &goals); err != nil {
			return wallets.Wallet{}, fmt.Errorf("failed to read a goal paid: %w", err)
		}
		kept.Paid[rates.Kind(kind)] = uint64(goals) //nolint:gosec // a bigint column with a CHECK (> 0).
	}
	if err := rows.Err(); err != nil {
		return wallets.Wallet{}, fmt.Errorf("failed to read the goals paid: %w", err)
	}
	return kept.Restore(), nil
}

func (s *Store) Save(ctx context.Context, wallet wallets.Wallet, entries ...wallets.Entry) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // each step named it.
		tx := s.db.On(ctx)
		for _, entry := range entries {
			var operator *uuid.UUID
			if entry.Operator.Account != (wallets.AccountID{}) {
				id := uuid.UUID(entry.Operator.Account)
				operator = &id
			}
			written, err := tx.ExecContext(ctx, `
				INSERT INTO ledger (id, account_id, coins, source, at, operator_account, operator_client, reason)
				VALUES ($1, $2, $3, $4::entry_source, $5, $6, $7, $8) ON CONFLICT (id) DO NOTHING
			`, uuid.UUID(entry.ID), uuid.UUID(entry.Account), entry.Coins, string(entry.Source), entry.At.UTC(), operator,
				entry.Operator.Client, entry.Reason)
			if err != nil {
				return fmt.Errorf("failed to write an entry: %w", err)
			}
			count, err := written.RowsAffected()
			if err != nil {
				return fmt.Errorf("failed to count an entry: %w", err)
			}
			if count == 0 {
				return fmt.Errorf("%w: %s", wallets.ErrEntryKept, entry.ID)
			}
		}

		snapshot := wallet.TakeSnapshot()
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO wallets (account_id, balance) VALUES ($1, $2)
			ON CONFLICT (account_id) DO UPDATE SET balance = excluded.balance
		`, uuid.UUID(snapshot.Account), int64(snapshot.Balance)); err != nil { //nolint:gosec // the wallet keeps it under MaxInt64.
			return fmt.Errorf("failed to write the wallet: %w", err)
		}

		kinds := make([]string, 0, len(snapshot.Paid))
		goals := make([]int64, 0, len(snapshot.Paid))
		for kind, paid := range snapshot.Paid {
			kinds = append(kinds, string(kind))
			goals = append(goals, int64(paid)) //nolint:gosec // goals summed, far under MaxInt64.
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO paid_goals (account_id, kind, goals)
			SELECT $1, paid.kind, paid.goals FROM unnest($2::mission_kind[], $3::bigint[]) AS paid (kind, goals)
			ON CONFLICT (account_id, kind) DO UPDATE SET goals = excluded.goals
		`, uuid.UUID(snapshot.Account), pq.Array(kinds), pq.Array(goals)); err != nil {
			return fmt.Errorf("failed to write the goals paid: %w", err)
		}
		return nil
	})
}

func (s *Store) Forget(ctx context.Context, account wallets.AccountID) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // each step named it.
		for _, table := range []string{"ledger", "paid_goals", "wallets"} {
			if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM `+table+` WHERE account_id = $1`, uuid.UUID(account)); err != nil {
				return fmt.Errorf("failed to forget the %s: %w", table, err)
			}
		}
		return nil
	})
}
