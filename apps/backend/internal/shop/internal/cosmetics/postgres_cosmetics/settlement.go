package postgres_cosmetics

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

// An intent may be unknown to both transactions when a refund races confirmation.
// Serialize them before reading either the order's intent or its reversal.
func lockIntent(ctx context.Context, db cppg.Querier, intent payments.IntentID) error {
	if _, err := db.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 1))`, intent); err != nil {
		return fmt.Errorf("lock cosmetic intent: %w", err)
	}
	return nil
}

func (s Store) Apply(ctx context.Context, o cosmetics.Order, result cosmetics.Result, at time.Time) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		state := result.State
		var reversed sql.NullTime
		if result.Intent != "" {
			if err := lockIntent(ctx, db, result.Intent); err != nil {
				return err
			}
			err := db.QueryRowContext(ctx, `SELECT reversed_at FROM cosmetic_reversals WHERE intent_hash=sha256($1::bytea)`,
				result.Intent).Scan(&reversed)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("check early cosmetic reversal: %w", err)
			}
			if reversed.Valid {
				state = cosmetics.Reversed
			}
		}
		var changed cosmetics.OrderID
		err := db.QueryRowContext(ctx, `UPDATE cosmetic_orders SET state=$3,intent=COALESCE(NULLIF($4,''),intent),
   paid_at=CASE WHEN $3 IN ('paid','reversed') THEN $5::timestamptz ELSE NULL END,reversed_at=$6
   WHERE id=$1 AND COALESCE(session_id,'')=$2 AND state IN ('pending','processing')
   AND (intent IS NULL OR intent=$4) RETURNING id`, o.ID, o.Session, state, result.Intent, at, reversed).Scan(&changed)
		if errors.Is(err, sql.ErrNoRows) {
			var terminal bool
			if err := db.QueryRowContext(ctx, `SELECT state NOT IN ('pending','processing') FROM cosmetic_orders WHERE id=$1`,
				o.ID).Scan(&terminal); err != nil {
				return fmt.Errorf("check settled cosmetic order: %w", err)
			}
			if terminal {
				return nil
			}
			return cosmetics.ErrMismatch
		}
		if err != nil {
			return fmt.Errorf("update cosmetic payment: %w", err)
		}
		if state == cosmetics.Reversed || state == cosmetics.Failed || state == cosmetics.Expired {
			return release(ctx, db, changed)
		}
		return nil
	})
}

func (s Store) Reverse(ctx context.Context, intent payments.IntentID, at time.Time) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		if err := lockIntent(ctx, db, intent); err != nil {
			return err
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO cosmetic_reversals(intent_hash,reversed_at)
   VALUES (sha256($1::bytea),$2) ON CONFLICT DO NOTHING`, intent, at); err != nil {
			return fmt.Errorf("keep cosmetic reversal: %w", err)
		}
		var id cosmetics.OrderID
		err := db.QueryRowContext(ctx, `UPDATE cosmetic_orders SET state='reversed',reversed_at=$2
   WHERE intent=$1 AND state IN ('paid','processing') RETURNING id`, intent, at).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reverse cosmetic payment: %w", err)
		}
		return release(ctx, db, id)
	})
}

func release(ctx context.Context, db cppg.Querier, id cosmetics.OrderID) error {
	if _, err := db.ExecContext(ctx, `DELETE FROM cosmetic_items WHERE order_id=$1`, id); err != nil {
		return fmt.Errorf("release cosmetic items: %w", err)
	}
	return nil
}
