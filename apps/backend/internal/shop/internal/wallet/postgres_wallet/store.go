package postgres_wallet

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Store struct {
	db   cppg.Conn
	live bool
}

func New(db cppg.Conn) Store { return Store{db: db} }

func (s Store) InMode(live bool) Store {
	s.live = live
	return s
}

var _ wallet.Store = Store{}

func (s Store) HasOrders(ctx context.Context) (bool, error) {
	var exists bool
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM wallet_orders)
		OR EXISTS (SELECT FROM wallet_direct_returns)
		OR EXISTS (SELECT FROM wallet_gifts)`).Scan(&exists); err != nil {
		return false, fmt.Errorf("check for wallet orders: %w", err)
	}
	return exists, nil
}

// The same buyer lock, permanent inventory and grants are shared with direct
// sales. Never let a paused wallet change mode or mix test and live purchases.
// Older flag receipts without mode evidence remain unclassified.
func (s Store) CheckMode(ctx context.Context, live bool) error {
	if live != s.live {
		return fmt.Errorf("%w: wallet store and Stripe modes differ", wallet.ErrUnavailable)
	}
	var mismatch bool
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM wallet_orders WHERE livemode <> $1)
	OR EXISTS (SELECT FROM wallet_gifts WHERE livemode <> $1)
	OR EXISTS (SELECT FROM payments WHERE livemode <> $1)
	OR EXISTS (SELECT FROM cosmetic_orders WHERE checkout_live <> $1 OR livemode <> $1)`, live).Scan(&mismatch); err != nil {
		return fmt.Errorf("check wallet receipt modes: %w", err)
	}
	if mismatch {
		return fmt.Errorf("%w: wallet and prior orders require the original Stripe environment", wallet.ErrUnavailable)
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
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT COALESCE(sum(delta),0) FROM (
		SELECT e.delta FROM wallet_entries e JOIN wallet_orders o ON o.id=e.order_id
		WHERE e.account_id=$1 AND o.livemode=$2
		UNION ALL
		SELECT r.delta FROM wallet_direct_returns r JOIN payments p ON p.id=r.payment_id
		WHERE p.account_id=$1 AND p.livemode=$2
		UNION ALL
		SELECT delta FROM wallet_gifts WHERE account_id=$1 AND livemode=$2
	) entries`,
		buyer.String(), s.live).Scan(&balance); err != nil {
		return 0, fmt.Errorf("sum wallet entries: %w", err)
	}
	return balance, nil
}

// A delayed webhook can make funds available well after the provider's paid_at.
func (s Store) LastCredit(ctx context.Context, buyer orders.AccountID, start, end time.Time) (time.Time, error) {
	var at *time.Time
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT max(credited_at) FROM wallet_orders
	WHERE account_id=$1 AND livemode=$2 AND kind='topup' AND state='paid' AND agreed_at >= $3 AND agreed_at < $4`,
		buyer.String(), s.live, start, end).Scan(&at)
	if err != nil {
		return time.Time{}, fmt.Errorf("read latest verified top-up: %w", err)
	}
	if at == nil {
		return time.Time{}, nil
	}
	return *at, nil
}

func (s Store) Activity(ctx context.Context, buyer orders.AccountID) ([]wallet.Activity, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `(SELECT id,request_id,sku,COALESCE(net,0),cents-refunded_cents,
	refunded_cents,COALESCE(revoked,0),COALESCE(returned,0),state,agreed_at FROM wallet_orders o
	CROSS JOIN LATERAL (
		SELECT sum(delta) AS net, -sum(delta) FILTER (WHERE reason='reversal') AS revoked,
			sum(delta) FILTER (WHERE reason IN ('refund','flag_withdrawn')) AS returned
		FROM wallet_entries WHERE order_id=o.id
	) postings
	WHERE account_id=$1 AND livemode=$2 ORDER BY agreed_at DESC,id DESC LIMIT 50)
	UNION ALL
	SELECT r.id,r.id,'flag.'||p.plan::text,r.delta,0,0,0,r.delta,'refunded',r.recorded_at
	FROM wallet_direct_returns r JOIN payments p ON p.id=r.payment_id WHERE p.account_id=$1 AND p.livemode=$2
	UNION ALL
	SELECT id,id,'wallet.gift',delta,0,0,0,0,'delivered',recorded_at
	FROM wallet_gifts WHERE account_id=$1 AND livemode=$2
	ORDER BY agreed_at DESC,id DESC LIMIT 50`, buyer.String(), s.live)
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

func post(ctx context.Context, db cppg.Querier, id wallet.ID, reason string, delta int64, at time.Time) error {
	if _, err := db.ExecContext(ctx, `INSERT INTO wallet_entries(account_id,order_id,reason,delta,recorded_at)
	SELECT account_id,id,$2,$3,$4 FROM wallet_orders WHERE id=$1`, id, reason, delta, at); err != nil {
		return fmt.Errorf("post wallet %s: %w", reason, err)
	}
	return nil
}

const xsollaRefundWindow = "180 days"

func (s Store) Due(ctx context.Context, at time.Time) ([]wallet.Work, error) {
	// A fully refunded card payment can still have a late refund failure.
	// The daily sweep must never crowd out pending receipts or deliveries.
	rows, err := s.db.On(ctx).QueryContext(ctx, `WITH pending AS (
	SELECT id FROM wallet_orders WHERE state IN ('pending','processing') AND check_at<=$1 AND livemode=$4
	ORDER BY check_at LIMIT 32 FOR UPDATE SKIP LOCKED), paid AS (
	SELECT id FROM wallet_orders WHERE state IN ('paid','reversed') AND check_at<=$1 AND livemode=$4
	ORDER BY check_at LIMIT 8 FOR UPDATE SKIP LOCKED)
	UPDATE wallet_orders SET check_at=CASE
		WHEN state IN ('paid','reversed') AND payment_method<>'card' AND
			(state='reversed' OR paid_at<$1::timestamptz-$5::interval) THEN 'infinity'::timestamptz
		WHEN state IN ('paid','reversed') THEN $3::timestamptz
		WHEN payment_method<>'card' AND agreed_at<$1::timestamptz-interval '2 hours' THEN $1::timestamptz+interval '30 minutes'
		ELSE $2::timestamptz END
	WHERE id IN (SELECT id FROM pending UNION ALL SELECT id FROM paid)
	RETURNING id,account_id,CASE WHEN kind='spend' THEN request_id::text ELSE '' END,payment_method<>'card'`,
		at, at.Add(2*time.Minute), at.Add(24*time.Hour), s.live, xsollaRefundWindow)
	if err != nil {
		return nil, fmt.Errorf("claim wallet retries: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var work []wallet.Work
	for rows.Next() {
		var w wallet.Work
		var buyer uuid.UUID
		if err := rows.Scan(&w.ID, &buyer, &w.SpendRequest, &w.Xsolla); err != nil {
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
