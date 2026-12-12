package postgres_wallet

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Store struct{ db cppg.Conn }

func New(db cppg.Conn) Store { return Store{db: db} }

var _ wallet.Store = Store{}

func (s Store) HasOrders(ctx context.Context) (bool, error) {
	var exists bool
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM wallet_orders)`).Scan(&exists); err != nil {
		return false, fmt.Errorf("check for wallet orders: %w", err)
	}
	return exists, nil
}

// Only mount a new or paused wallet in an isolated sandbox.
func (s Store) CheckMode(ctx context.Context, live bool) error {
	var mismatch bool
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT $1::boolean OR EXISTS (SELECT FROM payments WHERE livemode)
	OR EXISTS (SELECT FROM cosmetic_orders WHERE checkout_live OR livemode)`, live).Scan(&mismatch); err != nil {
		return fmt.Errorf("check wallet receipt modes: %w", err)
	}
	if mismatch {
		return fmt.Errorf("%w: Shekels require an isolated test database and test Stripe keys", wallet.ErrUnavailable)
	}
	return nil
}

// Share the legacy cosmetic collection lock for every change in buying power.
// Readers never need an account row, including for a new buyer with zero balance.
func lockBuyer(ctx context.Context, db cppg.Querier, buyer orders.AccountID) error {
	if _, err := db.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, buyer.String()); err != nil {
		return fmt.Errorf("lock wallet: %w", err)
	}
	return nil
}

func (s Store) Balance(ctx context.Context, buyer orders.AccountID) (int64, error) {
	var balance int64
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT COALESCE(sum(delta),0) FROM wallet_entries WHERE account_id=$1`,
		buyer.String()).Scan(&balance); err != nil {
		return 0, fmt.Errorf("sum wallet entries: %w", err)
	}
	return balance, nil
}

func (s Store) Activity(ctx context.Context, buyer orders.AccountID) ([]wallet.Activity, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT id,request_id,sku,COALESCE(net,0),cents-refunded_cents,
	refunded_cents,COALESCE(revoked,0),COALESCE(returned,0),state,agreed_at FROM wallet_orders o
	CROSS JOIN LATERAL (
		SELECT sum(delta) AS net, -sum(delta) FILTER (WHERE reason='reversal') AS revoked,
			sum(delta) FILTER (WHERE reason='refund') AS returned
		FROM wallet_entries WHERE order_id=o.id
	) postings
	WHERE account_id=$1 ORDER BY agreed_at DESC,id DESC LIMIT 50`, buyer.String())
	if err != nil {
		return nil, fmt.Errorf("query recent wallet orders: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var activity []wallet.Activity
	for rows.Next() {
		var a wallet.Activity
		if err := rows.Scan(&a.ID, &a.RequestID, &a.SKU, &a.Delta, &a.Cents, &a.RefundedCents,
			&a.RevokedShekels, &a.ReturnedShekels, &a.State, &a.At); err != nil {
			return nil, fmt.Errorf("scan wallet activity: %w", err)
		}
		activity = append(activity, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read wallet activity: %w", err)
	}
	return activity, nil
}

func remember(ctx context.Context, db cppg.Querier, buyer orders.AccountID, requestID string, id wallet.ID) error {
	if _, err := db.ExecContext(ctx, `INSERT INTO wallet_requests(account_id,request_id,order_id) VALUES ($1,$2,$3)`,
		buyer.String(), requestID, id); err != nil {
		return fmt.Errorf("keep wallet request: %w", err)
	}
	return nil
}

func post(ctx context.Context, db cppg.Querier, id wallet.ID, reason string, delta int64, refunded uint32, at time.Time) error {
	if _, err := db.ExecContext(ctx, `INSERT INTO wallet_entries(account_id,order_id,reason,delta,refunded_cents,recorded_at)
	SELECT account_id,id,$2,$3,$4,COALESCE($5::timestamptz,now()) FROM wallet_orders WHERE id=$1`,
		id, reason, delta, refunded, sql.NullTime{Time: at, Valid: !at.IsZero()}); err != nil {
		return fmt.Errorf("post wallet %s: %w", reason, err)
	}
	return nil
}

func (s Store) Due(ctx context.Context, at time.Time) ([]wallet.Work, error) {
	// Check a separate bounded batch of paid orders for missed reversals.
	// The daily sweep must never crowd out pending receipts or deliveries.
	rows, err := s.db.On(ctx).QueryContext(ctx, `WITH pending AS (
	SELECT id FROM wallet_orders WHERE state IN ('pending','processing') AND check_at<=$1
	ORDER BY check_at LIMIT 32 FOR UPDATE SKIP LOCKED), paid AS (
	SELECT id FROM wallet_orders WHERE state='paid' AND check_at<=$1
	ORDER BY check_at LIMIT 8 FOR UPDATE SKIP LOCKED)
	UPDATE wallet_orders SET check_at=CASE WHEN state='paid' THEN $3::timestamptz ELSE $2::timestamptz END
	WHERE id IN (SELECT id FROM pending UNION ALL SELECT id FROM paid)
	RETURNING id,account_id,CASE WHEN kind='spend' THEN request_id::text ELSE '' END`,
		at, at.Add(2*time.Minute), at.Add(24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("claim wallet retries: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var work []wallet.Work
	for rows.Next() {
		var w wallet.Work
		var buyer uuid.UUID
		if err := rows.Scan(&w.ID, &buyer, &w.SpendRequest); err != nil {
			return nil, fmt.Errorf("scan wallet retry: %w", err)
		}
		w.Buyer = orders.AccountID(buyer)
		work = append(work, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read wallet retries: %w", err)
	}
	return work, nil
}
