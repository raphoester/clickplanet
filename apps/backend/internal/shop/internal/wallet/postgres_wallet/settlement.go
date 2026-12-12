package postgres_wallet

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

// Both paths take the intent lock before the buyer lock. The intent can be
// unknown to Shop when a refund arrives during Stripe verification.
func lockIntent(ctx context.Context, db cppg.Querier, intent payments.IntentID) error {
	if _, err := db.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 2))`, intent); err != nil {
		return fmt.Errorf("lock wallet intent: %w", err)
	}
	return nil
}

func (s Store) Apply(ctx context.Context, o wallet.TopUp, result wallet.Result) error {
	switch result.State {
	case wallet.Paid:
		if result.LiveMode == nil || *result.LiveMode || result.PaidAt.IsZero() || result.Intent == "" || result.RefundedCents > o.Quote.Cents {
			return wallet.ErrMismatch
		}
	case wallet.Processing, wallet.Failed:
		if result.Intent == "" {
			return wallet.ErrMismatch
		}
	case wallet.Expired:
	default:
		return wallet.ErrMismatch
	}
	if o.Session == "" && (result.State != wallet.Expired || result.Intent != "") {
		return wallet.ErrMismatch
	}
	return s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		if result.Intent != "" {
			if err := lockIntent(ctx, db, result.Intent); err != nil {
				return err
			}
		}
		if err := lockBuyer(ctx, db, o.Buyer); err != nil {
			return err
		}
		// Recheck binding under a row lock. An unpublished expiry can race
		// Bind, which never needs to take the buyer lock itself.
		current, err := readOrder(db.QueryRowContext(ctx, topUpColumns+`AND id=$1 FOR UPDATE`, o.ID))
		if err != nil {
			return err
		}
		if current.Session != o.Session || current.Buyer != o.Buyer || current.Quote != o.Quote ||
			(current.Intent != "" && current.Intent != result.Intent) {
			return wallet.ErrMismatch
		}
		// Concurrent verifications can see different cumulative refunds. Keep
		// the stronger result even after the first verification posted credit.
		if current.State == wallet.Paid && result.State == wallet.Paid {
			return reconcile(ctx, db, current, result)
		}
		if current.State != wallet.Pending && current.State != wallet.Processing {
			return nil
		}
		var paid sql.NullTime
		if result.State == wallet.Paid {
			paid = sql.NullTime{Time: result.PaidAt, Valid: true}
		}
		if _, err := db.ExecContext(ctx, `UPDATE wallet_orders SET state=$2,intent=NULLIF($3,''),paid_at=$4,
			check_at=COALESCE($4::timestamptz+interval '24 hours',check_at) WHERE id=$1`,
			current.ID, result.State, result.Intent, paid); err != nil {
			return fmt.Errorf("record checkout state: %w", err)
		}
		if !paid.Valid {
			return nil
		}
		if err := post(ctx, db, current.ID, "credit", int64(current.Quote.Quantity), 0, result.PaidAt); err != nil {
			return err
		}
		current.State = wallet.Paid
		return reconcile(ctx, db, current, result)
	})
}

func reconcile(ctx context.Context, db cppg.Querier, o wallet.TopUp, result wallet.Result) error {
	// A signed notice may have preceded the first verification. A fresh
	// provider read may instead be the first evidence of a reversal.
	r := wallet.Reversal{Intent: result.Intent}
	err := db.QueryRowContext(ctx, `SELECT cents,reversed_at FROM wallet_reversals WHERE intent_hash=sha256($1::bytea)`,
		result.Intent).Scan(&r.Cents, &r.At)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("read early reversal: %w", err)
	}
	if err == nil && r.Cents == 0 {
		r.Cents = o.Quote.Cents
	}
	cents := result.RefundedCents
	if result.Disputed {
		cents = o.Quote.Cents
	}
	if cents > r.Cents {
		// Retrieval has no refund timestamp. Use the posting time instead
		// of dating a newly discovered reversal to the original purchase.
		r = wallet.Reversal{Intent: result.Intent, Cents: cents}
	}
	if r.Cents == 0 {
		return nil
	}
	return reverse(ctx, db, o, r)
}

func (s Store) Reverse(ctx context.Context, r wallet.Reversal) (bool, error) {
	var matched bool
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		if err := lockIntent(ctx, db, r.Intent); err != nil {
			return err
		}
		// The zero sentinel is a full loss, stronger than any partial refund.
		_, err := db.ExecContext(ctx, `INSERT INTO wallet_reversals(intent_hash,cents,reversed_at) VALUES (sha256($1::bytea),$2,$3)
		ON CONFLICT (intent_hash) DO UPDATE SET cents=excluded.cents,reversed_at=excluded.reversed_at
		WHERE wallet_reversals.cents>0 AND (excluded.cents=0 OR excluded.cents>wallet_reversals.cents)`, r.Intent, r.Cents, r.At)
		if err != nil {
			return fmt.Errorf("keep reversal watermark: %w", err)
		}
		o, err := readOrder(db.QueryRowContext(ctx, topUpColumns+`AND intent=$1`, r.Intent))
		if errors.Is(err, wallet.ErrUnknown) {
			return nil
		}
		if err != nil {
			return err
		}
		matched = true
		if o.State != wallet.Paid {
			return nil
		}
		if err := lockBuyer(ctx, db, o.Buyer); err != nil {
			return err
		}
		return reverse(ctx, db, o, r)
	})
	return matched, err
}

// Round down on the cumulative refund, then subtract what was already
// revoked. Splitting a refund or replaying an older event cannot alter it.
func reverse(ctx context.Context, db cppg.Querier, o wallet.TopUp, r wallet.Reversal) error {
	if r.Cents == 0 {
		r.Cents = o.Quote.Cents
	}
	if r.Cents > o.Quote.Cents {
		return wallet.ErrMismatch
	}
	if r.Cents <= o.RefundedCents {
		return nil
	}
	_, err := db.ExecContext(ctx, `UPDATE wallet_orders SET refunded_cents=$2,
		state=CASE WHEN cents=$2 THEN 'reversed' ELSE 'paid' END WHERE id=$1`, o.ID, r.Cents)
	if err != nil {
		return fmt.Errorf("record top-up reversal: %w", err)
	}
	before := o.NetCredited()
	o.RefundedCents = r.Cents
	delta := int64(o.NetCredited()) - int64(before)
	if delta == 0 {
		return nil
	}
	return post(ctx, db, o.ID, "reversal", delta, r.Cents, r.At)
}
