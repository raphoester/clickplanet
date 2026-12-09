package postgres_ask_store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// "push": auth's advisory locks are its own, by schema; this one names an account's ask.
const askLock = 0x70757368

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ pushasks.Store = (*Store)(nil)

func (s *Store) Save(ctx context.Context, saved ...pushasks.Ask) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		for _, ask := range saved {
			kept := ask.TakeSnapshot()
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO push_asks (id, account_id, step, device, reask, taken_at)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (id) DO UPDATE SET
					account_id = EXCLUDED.account_id, step = EXCLUDED.step, device = EXCLUDED.device,
					reask = EXCLUDED.reask, taken_at = EXCLUDED.taken_at
			`,
				uuid.UUID(kept.ID), holder(kept.Account), string(kept.Step), string(kept.Device), kept.Reask, kept.At.UTC(),
			); err != nil {
				return fmt.Errorf("failed to upsert a push ask: %w", err)
			}
		}
		return nil
	})
}

// An anonymized step has no account: NULL.
func holder(account pushasks.AccountID) uuid.NullUUID {
	return uuid.NullUUID{UUID: uuid.UUID(account), Valid: account != pushasks.AccountID{}}
}

func (s *Store) Of(ctx context.Context, account pushasks.AccountID) (pushasks.Asked, error) {
	tx := s.db.On(ctx)
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, askLock, account.String()); err != nil {
		return nil, fmt.Errorf("failed to lock the account's push asks: %w", err)
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id, account_id, step, device, reask, taken_at
		FROM push_asks
		WHERE account_id = $1
		ORDER BY taken_at, id
	`, uuid.UUID(account))
	if err != nil {
		return nil, fmt.Errorf("failed to read the push asks: %w", err)
	}
	defer func() { _ = rows.Close() }()

	found := pushasks.Asked{}
	for rows.Next() {
		var (
			id      uuid.UUID
			account uuid.NullUUID
			step    string
			device  string
			reask   bool
			at      time.Time
		)
		if err := rows.Scan(&id, &account, &step, &device, &reask, &at); err != nil {
			return nil, fmt.Errorf("failed to read a push ask: %w", err)
		}
		ask, err := pushasks.Snapshot{
			ID: pushasks.AskID(id), Account: pushasks.AccountID(account.UUID), Step: pushasks.Step(step),
			Device: pushasks.Device(device), Reask: reask, At: at.UTC(),
		}.Restore()
		if err != nil {
			return nil, fmt.Errorf("failed to restore the push ask %s: %w", id, err)
		}
		found = append(found, ask)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the push asks: %w", err)
	}
	return found, nil
}
