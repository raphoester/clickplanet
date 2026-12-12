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

// Preserve earlier sandbox hashes. Live refunds must never match those hashes.
func (s Store) reversalKey(intent payments.IntentID) string {
	if s.live {
		return "live:" + intent.String()
	}
	return intent.String()
}

func (s Store) Apply(ctx context.Context, o cosmetics.Order, result cosmetics.Result) error {
	if s.live != o.LiveMode {
		return cosmetics.ErrMismatch
	}
	// A reversal proves neither the original amount nor the time money changed hands.
	var paid sql.NullTime
	if result.State == cosmetics.Paid {
		if result.Intent == "" || result.PaidAt.IsZero() || result.LiveMode == nil || *result.LiveMode != s.live {
			return cosmetics.ErrMismatch
		}
		paid = sql.NullTime{Time: result.PaidAt, Valid: true}
	}
	return s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		state := result.State
		var reversed sql.NullTime
		if result.Intent != "" {
			if err := lockIntent(ctx, db, result.Intent); err != nil {
				return err
			}
			err := db.QueryRowContext(ctx, `SELECT reversed_at FROM cosmetic_reversals WHERE intent_hash=sha256($1::bytea)`,
				s.reversalKey(result.Intent)).Scan(&reversed)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("check early cosmetic reversal: %w", err)
			}
			if reversed.Valid {
				state = cosmetics.Reversed
			}
		}
		err := db.QueryRowContext(ctx, `UPDATE cosmetic_orders SET
   state=CASE WHEN state='reversed' THEN state ELSE $3 END, intent=NULLIF($4,''),
   paid_at=$5, reversed_at=COALESCE(reversed_at,$6), livemode=CASE WHEN $5::timestamptz IS NOT NULL THEN $7::boolean END
   WHERE id=$1 AND checkout_live=$8 AND COALESCE(session_id,'')=$2 AND `+needsConfirmation+`
   AND (intent IS NULL OR intent=$4) RETURNING state`, o.ID, o.Session, state, result.Intent, paid, reversed, result.LiveMode, s.live).Scan(&state)
		if errors.Is(err, sql.ErrNoRows) {
			var terminal bool
			if err := db.QueryRowContext(ctx, `SELECT NOT `+needsConfirmation+` FROM cosmetic_orders WHERE id=$1`,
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
			return release(ctx, db, o.ID)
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
   VALUES (sha256($1::bytea),$2) ON CONFLICT DO NOTHING`, s.reversalKey(intent), at); err != nil {
			return fmt.Errorf("keep cosmetic reversal: %w", err)
		}
		var id cosmetics.OrderID
		// Expiry or failure can win the intent lock just before this notice. Keep the
		// matching order recoverable even when its items have already been released.
		err := db.QueryRowContext(ctx, `UPDATE cosmetic_orders SET state='reversed',reversed_at=$2
   WHERE intent=$1 AND checkout_live=$3 AND state<>'reversed' RETURNING id`, intent, at, s.live).Scan(&id)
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
