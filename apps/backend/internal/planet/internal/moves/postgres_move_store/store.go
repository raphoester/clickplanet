package postgres_move_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

const offerLock = 0x6d6f7665

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ moves.Store = (*Store)(nil)

func (s *Store) Change(
	ctx context.Context, account moves.AccountID, flag string, change func(moves.Offer) (moves.Offer, error),
) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the steps name what failed.
		tx := s.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`,
			offerLock, account.String()+"/"+flag); err != nil {
			return fmt.Errorf("failed to lock the offer: %w", err)
		}
		before, err := scan(tx.QueryRowContext(ctx,
			`SELECT account_id, flag, state, decided_at FROM move_offers WHERE account_id = $1 AND flag = $2`,
			uuid.UUID(account), flag))
		if errors.Is(err, moves.ErrNoOffer) {
			before = moves.Offer{}
		} else if err != nil {
			return err
		}
		after, err := change(before)
		if err != nil {
			return err
		}
		kept := after.TakeSnapshot()
		if kept == before.TakeSnapshot() || kept.State == "" {
			return nil
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO move_offers (account_id, flag, state, decided_at) VALUES ($1, $2, $3::move_offer_state, $4)
			ON CONFLICT (account_id, flag) DO UPDATE SET state = EXCLUDED.state, decided_at = EXCLUDED.decided_at
		`, uuid.UUID(kept.Account), kept.Flag, string(kept.State), kept.DecidedAt.UTC()); err != nil {
			return fmt.Errorf("failed to keep the offer: %w", err)
		}
		return nil
	})
}

func (s *Store) Waiting(ctx context.Context, account moves.AccountID) (moves.Offer, error) {
	return scan(s.db.On(ctx).QueryRowContext(ctx, `
		SELECT account_id, flag, state, decided_at FROM move_offers
		WHERE account_id = $1 AND state = 'waiting' ORDER BY decided_at, flag LIMIT 1
	`, uuid.UUID(account)))
}

func scan(row *sql.Row) (moves.Offer, error) {
	var (
		account uuid.UUID
		kept    moves.Snapshot
		state   string
	)
	err := row.Scan(&account, &kept.Flag, &state, &kept.DecidedAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return moves.Offer{}, moves.ErrNoOffer
	case err != nil:
		return moves.Offer{}, fmt.Errorf("failed to read the offer: %w", err)
	}
	kept.Account, kept.State = moves.AccountID(account), moves.State(state)
	return kept.Restore() //nolint:wrapcheck // the snapshot names it.
}
