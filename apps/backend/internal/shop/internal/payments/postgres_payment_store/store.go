package postgres_payment_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

// "pint": the shop's advisory locks are its own, by schema; this one names a PaymentIntent.
const intentLock = 0x70696e74

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ payments.Store = (*Store)(nil)

const columns = `id, account_id, plan::text, target_kind::text, target, agreed_at, intent, coalesce(subscription, ''),
	amount, currency, state::text, paid_at, decided_at`

func (s *Store) Payment(ctx context.Context, id payments.PaymentID) (payments.Payment, error) {
	return s.one(ctx, `SELECT `+columns+` FROM payments WHERE id = $1 FOR UPDATE`, id.String())
}

func (s *Store) OfIntent(ctx context.Context, intent payments.IntentID) (payments.Payment, error) {
	if err := s.lock(ctx, intent); err != nil {
		return payments.Payment{}, err
	}
	return s.one(ctx, `SELECT `+columns+` FROM payments WHERE intent = $1 FOR UPDATE`, intent.String())
}

// A row that is not there yet locks nothing: a payment and its refund told at once wait on the intent instead.
func (s *Store) lock(ctx context.Context, intent payments.IntentID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, intentLock,
		intent.String()); err != nil {
		return fmt.Errorf("failed to lock the intent %s: %w", intent, err)
	}
	return nil
}

func (s *Store) OfTarget(ctx context.Context, target orders.Target) ([]payments.Payment, error) {
	kind, id := target.Kept()
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT `+columns+` FROM payments
		WHERE target_kind = $1::target_kind AND target = $2 ORDER BY paid_at, id`, string(kind), id)
	if err != nil {
		return nil, fmt.Errorf("failed to read the payments for %s: %w", id, err)
	}
	defer func() { _ = rows.Close() }()
	var paid []payments.Payment
	for rows.Next() {
		payment, err := paymentOf(rows.Scan)
		if err != nil {
			return nil, err
		}
		paid = append(paid, payment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the payments for %s: %w", id, err)
	}
	return paid, nil
}

func (s *Store) one(ctx context.Context, query string, arg string) (payments.Payment, error) {
	payment, err := paymentOf(s.db.On(ctx).QueryRowContext(ctx, query, arg).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return payments.Payment{}, fmt.Errorf("%s: %w", arg, payments.ErrUnknownPayment)
	}
	return payment, err
}

func paymentOf(scan func(dest ...any) error) (payments.Payment, error) {
	var kept payments.Snapshot
	var id, plan, kind, target, intent, subscription, state string
	var account uuid.UUID
	err := scan(&id, &account, &plan, &kind, &target, &kept.Order.AgreedAt, &intent, &subscription, &kept.Amount,
		&kept.Currency, &state, &kept.PaidAt, &kept.DecidedAt)
	if err != nil {
		return payments.Payment{}, fmt.Errorf("failed to read a payment: %w", err)
	}
	kept.Order.Target, err = orders.TargetOf(orders.TargetKind(kind), target)
	if err != nil {
		return payments.Payment{}, fmt.Errorf("the payment %s: %w", id, err)
	}
	kept.ID, kept.Order.Buyer, kept.Order.Plan = payments.PaymentID(id), orders.AccountID(account), plans.Plan(plan)
	kept.Intent, kept.Subscription = payments.IntentID(intent), renewals.SubscriptionID(subscription)
	kept.State = payments.State(state)
	kept.Order.AgreedAt, kept.PaidAt, kept.DecidedAt = kept.Order.AgreedAt.UTC(), kept.PaidAt.UTC(), kept.DecidedAt.UTC()
	payment, err := kept.Restore()
	if err != nil {
		return payments.Payment{}, fmt.Errorf("failed to restore a payment kept: %w", err)
	}
	return payment, nil
}

func (s *Store) Save(ctx context.Context, payment payments.Payment) error {
	kept := payment.TakeSnapshot()
	kind, target := kept.Order.Target.Kept()
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO payments (id, account_id, plan, target_kind, target, agreed_at, intent, subscription, amount, currency,
			state, paid_at, decided_at)
		VALUES ($1, $2, $3::plan, $4::target_kind, $5, $6, $7, NULLIF($8, ''), $9, $10, $11::payment_state, $12, $13)
		ON CONFLICT (id) DO UPDATE SET state = EXCLUDED.state, decided_at = EXCLUDED.decided_at
	`, kept.ID.String(), uuid.UUID(kept.Order.Buyer), string(kept.Order.Plan), string(kind), target,
		kept.Order.AgreedAt.UTC(), kept.Intent.String(), kept.Subscription.String(), kept.Amount, kept.Currency,
		string(kept.State), kept.PaidAt.UTC(), kept.DecidedAt.UTC()); err != nil {
		return fmt.Errorf("failed to keep the payment %s: %w", kept.ID, err)
	}
	return nil
}

func (s *Store) EarlyTakeBack(ctx context.Context, intent payments.IntentID) (payments.EarlyTakeBack, bool, error) {
	if err := s.lock(ctx, intent); err != nil {
		return payments.EarlyTakeBack{}, false, err
	}
	early := payments.EarlyTakeBack{Intent: intent}
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT decided_at FROM early_takebacks WHERE intent = $1`,
		intent.String()).Scan(&early.At)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return payments.EarlyTakeBack{}, false, nil
	case err != nil:
		return payments.EarlyTakeBack{}, false, fmt.Errorf("failed to read whether %s was taken back early: %w",
			intent, err)
	}
	early.At = early.At.UTC()
	return early, true, nil
}

func (s *Store) KeepEarlyTakeBack(ctx context.Context, early payments.EarlyTakeBack) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO early_takebacks (intent, decided_at) VALUES ($1, $2) ON CONFLICT (intent) DO NOTHING
	`, early.Intent.String(), early.At.UTC()); err != nil {
		return fmt.Errorf("failed to keep that %s was taken back early: %w", early.Intent, err)
	}
	return nil
}

func (s *Store) ForgetEarlyTakeBacks(ctx context.Context, before time.Time) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM early_takebacks WHERE decided_at < $1`,
		before.UTC()); err != nil {
		return fmt.Errorf("failed to forget the early take-backs before %s: %w", before, err)
	}
	return nil
}
