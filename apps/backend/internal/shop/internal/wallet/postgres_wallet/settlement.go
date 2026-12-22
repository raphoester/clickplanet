package postgres_wallet

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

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

// Keep pre-migration digests for sandbox refunds. A live intent with the
// same identifier must never consume a sandbox reversal, even before binding.
func (s Store) reversalKey(intent payments.IntentID) string {
	if s.live {
		return "live:" + intent.String()
	}
	return intent.String()
}

func (s Store) Apply(ctx context.Context, o wallet.TopUp, result wallet.Result) error {
	if o.LiveMode != s.live || (result.LiveMode != nil && *result.LiveMode != s.live) {
		return wallet.ErrMismatch
	}
	switch result.State {
	case wallet.Paid:
		if result.LiveMode == nil || result.PaidAt.IsZero() || result.Intent == "" || result.RefundedCents > o.Quote.Cents {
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
	if !routed(o, result.Intent) || (result.Settlement.Recorded() && (o.Method.Provider() != wallet.Xsolla || result.State != wallet.Paid)) {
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
		current, err := s.readOrder(db.QueryRowContext(ctx, topUpColumns+`AND id=$1 FOR UPDATE`, o.ID))
		if err != nil {
			return err
		}
		if current.Session != o.Session || current.Buyer != o.Buyer || current.Quote != o.Quote || current.TaxCode != o.TaxCode ||
			current.LocalPayments != o.LocalPayments || current.Method != o.Method || current.Country != o.Country ||
			(current.Intent != "" && current.Intent != result.Intent) {
			return wallet.ErrMismatch
		}
		if err := keepSettlement(ctx, db, current.ID, result.Settlement); err != nil {
			return err
		}
		// An already credited payment can gain or lose refunds. Never
		// credit it a second time, even when the last refund was in full.
		if (current.State == wallet.Paid || current.State == wallet.Reversed) && result.State == wallet.Paid {
			return s.reconcile(ctx, db, current, result)
		}
		if current.State != wallet.Pending && current.State != wallet.Processing && !current.PayableLate(result.State) {
			return nil
		}
		var paid, verified sql.NullTime
		if result.State == wallet.Paid {
			paid = sql.NullTime{Time: result.PaidAt, Valid: true}
			verified = sql.NullTime{Time: result.VerifiedAt, Valid: !result.VerifiedAt.IsZero()}
		}
		if _, err := db.ExecContext(ctx, `UPDATE wallet_orders SET state=$2,intent=NULLIF($3,''),paid_at=$4,
			credited_at=$5,check_at=COALESCE($4::timestamptz+interval '24 hours',check_at) WHERE id=$1`,
			current.ID, result.State, result.Intent, paid, verified); err != nil {
			return fmt.Errorf("record checkout state: %w", err)
		}
		if !paid.Valid {
			return nil
		}
		if err := post(ctx, db, current.ID, "credit", int64(current.Quote.Quantity), result.PaidAt); err != nil {
			return err
		}
		current.State, current.Intent = wallet.Paid, result.Intent
		return s.reconcile(ctx, db, current, result)
	})
}

// An Xsolla payment is its order's number under another prefix, and no Stripe payment looks like one.
func routed(o wallet.TopUp, intent payments.IntentID) bool {
	if intent == "" {
		return true
	}
	if o.Method.Provider() == wallet.Xsolla {
		return wallet.IsXsollaOrderID(o.Session.String()) && intent == wallet.XsollaPayment(o.Session)
	}
	return !wallet.IsXsollaPaymentID(intent.String())
}

func (s Store) reconcile(ctx context.Context, db cppg.Querier, o wallet.TopUp, result wallet.Result) error {
	// Never promote the sum accompanying an ID snapshot to a permanent
	// floor. A stale snapshot can include a refund already known to have failed.
	if err := s.keepRefunds(ctx, db, result.Intent, result.Refunds, time.Time{}); err != nil {
		return err
	}
	if result.Disputed || (len(result.Refunds) == 0 && result.RefundedCents > 0) {
		cents := result.RefundedCents
		if result.Disputed {
			cents = 0
		}
		if err := s.keepReversal(ctx, db, result.Intent, cents, time.Time{}); err != nil {
			return err
		}
	}
	return s.adjust(ctx, db, o)
}

func (s Store) Reverse(ctx context.Context, r wallet.Reversal) (bool, error) {
	if r.Charge != "" || r.Intent == "" || r.At.IsZero() ||
		(r.Provider == wallet.Xsolla) != wallet.IsXsollaPaymentID(r.Intent.String()) {
		return false, wallet.ErrMismatch
	}
	if r.Refunds != nil && len(r.Refunds) == 0 {
		return false, nil
	}
	var matched bool
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		if err := lockIntent(ctx, db, r.Intent); err != nil {
			return err
		}
		o, err := s.readOrder(db.QueryRowContext(ctx, topUpColumns+`AND intent=$1`, r.Intent))
		if err != nil && !errors.Is(err, wallet.ErrUnknown) {
			return err
		}
		matched = err == nil
		settled := o.State == wallet.Paid || o.State == wallet.Reversed
		if settled {
			if err := lockBuyer(ctx, db, o.Buyer); err != nil {
				return err
			}
		}
		// Retain the evidence even for an untagged charge whose intent
		// isn't bound yet. The first payment will apply it under this lock.
		if len(r.Refunds) > 0 {
			if err := s.keepRefunds(ctx, db, r.Intent, r.Refunds, r.At); err != nil {
				return err
			}
		} else if err := s.keepReversal(ctx, db, r.Intent, r.Cents, r.At); err != nil {
			return err
		}
		if !settled {
			return nil
		}
		return s.adjust(ctx, db, o)
	})
	return matched, err
}

// Zero is reserved for a lost dispute. Positive legacy totals have no refund
// IDs to match against a failure, so those amounts can only increase.
func (s Store) keepReversal(ctx context.Context, db cppg.Querier, intent payments.IntentID, cents uint32, at time.Time) error {
	_, err := db.ExecContext(ctx, `INSERT INTO wallet_reversals(intent_hash,cents,reversed_at,livemode)
	VALUES (sha256($1::bytea),$2,COALESCE($3::timestamptz,clock_timestamp()),$4)
	ON CONFLICT (intent_hash) DO UPDATE SET cents=excluded.cents,reversed_at=excluded.reversed_at
	WHERE wallet_reversals.cents>0 AND (excluded.cents=0 OR excluded.cents>wallet_reversals.cents)`,
		s.reversalKey(intent), cents, sql.NullTime{Time: at, Valid: !at.IsZero()}, s.live)
	if err != nil {
		return fmt.Errorf("keep reversal watermark: %w", err)
	}
	return nil
}

// ID evidence and legacy cumulative totals can overlap. Only count the larger
// amount, and keep the full loss even if a subsequent lookup omits a dispute.
func (s Store) adjust(ctx context.Context, db cppg.Querier, o wallet.TopUp) error {
	var cents uint32
	err := db.QueryRowContext(ctx, `SELECT GREATEST(
		(SELECT CASE WHEN cents=0 THEN $2::bigint ELSE cents END FROM wallet_reversals WHERE intent_hash=sha256($1::bytea)),
		(SELECT COALESCE(sum(cents) FILTER (WHERE NOT failed),0) FROM wallet_refunds WHERE intent_hash=sha256($1::bytea))
	)`, s.reversalKey(o.Intent), o.Quote.Cents).Scan(&cents)
	if err != nil {
		return fmt.Errorf("read wallet reversal evidence: %w", err)
	}
	if cents > o.Quote.Cents && o.Method.Provider() != wallet.Xsolla {
		return wallet.ErrMismatch
	}
	cents = min(cents, o.Quote.Cents)
	if cents == o.RefundedCents {
		return nil
	}

	// Round once on each net total so an unwind exactly undoes the original
	// rounding. Both directions post on the database clock, even at zero units.
	before := o.NetCredited()
	money := int64(cents) - int64(o.RefundedCents)
	o.State, o.RefundedCents = wallet.Paid, cents
	delta := int64(o.NetCredited()) - int64(before)
	_, err = db.ExecContext(ctx, `WITH adjusted AS (
		UPDATE wallet_orders SET refunded_cents=$2, state=CASE WHEN cents=$2 THEN 'reversed' ELSE 'paid' END
		WHERE id=$1 RETURNING account_id,id,refunded_cents
	)
	INSERT INTO wallet_entries(account_id,order_id,reason,delta,refunded_cents,refund_delta_cents,recorded_at)
	SELECT account_id,id,'reversal',$3,refunded_cents,$4,clock_timestamp() FROM adjusted`, o.ID, cents, delta, money)
	if err != nil {
		return fmt.Errorf("post top-up reversal: %w", err)
	}
	return nil
}

// The first signed statement of a payment is kept. A later copy of the same notice changes nothing.
func keepSettlement(ctx context.Context, db cppg.Querier, id wallet.ID, s wallet.Settlement) error {
	if !s.Recorded() {
		return nil
	}
	_, err := db.ExecContext(ctx, `INSERT INTO wallet_xsolla_payments(order_id,livemode,transaction_id,payment_method_id,
		payment_method_name,payment,payment_currency,payout,payout_currency,xsolla_fee,xsolla_fee_currency,method_fee,
		method_fee_currency,recorded_at)
	SELECT id,livemode,$2,$3,$12,$4::numeric,$5,$6::numeric,$7,$8::numeric,$9,$10::numeric,$11,clock_timestamp()
	FROM wallet_orders WHERE id=$1
	ON CONFLICT (order_id) DO NOTHING`, id, s.Transaction, s.PaymentMethod, s.Payment.Amount, s.Payment.Currency,
		s.Payout.Amount, s.Payout.Currency, s.XsollaFee.Amount, s.XsollaFee.Currency, s.MethodFee.Amount, s.MethodFee.Currency,
		s.PaymentMethodName)
	if err != nil {
		return fmt.Errorf("keep Xsolla settlement: %w", err)
	}
	return nil
}

func (s Store) XsollaPayment(ctx context.Context, transaction int64) (wallet.TopUp, wallet.Settlement, error) {
	var id wallet.ID
	settlement := wallet.Settlement{Transaction: transaction}
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT order_id,payment_method_id,payment_method_name,payment::text,
		payment_currency,payout::text,payout_currency,xsolla_fee::text,xsolla_fee_currency,method_fee::text,method_fee_currency
	FROM wallet_xsolla_payments WHERE livemode=$2 AND transaction_id=$1`, transaction, s.live).Scan(&id,
		&settlement.PaymentMethod, &settlement.PaymentMethodName,
		&settlement.Payment.Amount, &settlement.Payment.Currency, &settlement.Payout.Amount, &settlement.Payout.Currency,
		&settlement.XsollaFee.Amount, &settlement.XsollaFee.Currency, &settlement.MethodFee.Amount, &settlement.MethodFee.Currency)
	if errors.Is(err, sql.ErrNoRows) {
		return wallet.TopUp{}, wallet.Settlement{}, wallet.ErrUnpaid
	}
	if err != nil {
		return wallet.TopUp{}, wallet.Settlement{}, fmt.Errorf("read Xsolla payment: %w", err)
	}
	order, err := s.Order(ctx, id)
	if err != nil {
		return wallet.TopUp{}, wallet.Settlement{}, err
	}
	return order, settlement, nil
}
