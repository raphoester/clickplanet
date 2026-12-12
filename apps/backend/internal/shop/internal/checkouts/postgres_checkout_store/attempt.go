package postgres_checkout_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

// "shco". A buyer's submission and its opened flag may name the same checkout. Lock the buyer across both.
const buyerLock = 0x7368636f

// Outstanding finds an unfinished checkout for any of the flag's aliases. A submitted name and a flag code have
// disjoint shapes. A paid order remains occupied until flags acknowledges it and the subscription is accounted for.
func (s *Store) Outstanding(ctx context.Context, buyer orders.AccountID, same []orders.Target) (checkouts.Attempt, error) {
	return s.outstanding(ctx, buyer, same, true)
}

// PendingPayment excludes delivered subscriptions. A running renewal bars a second plan, but the holder may add time.
func (s *Store) PendingPayment(ctx context.Context, buyer orders.AccountID, same []orders.Target) (checkouts.Attempt, error) {
	return s.outstanding(ctx, buyer, same, false)
}

func (s *Store) outstanding(ctx context.Context, buyer orders.AccountID, same []orders.Target, includeRenewals bool) (checkouts.Attempt, error) {
	db := s.db.On(ctx)
	if _, err := db.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, buyerLock, buyer.String()); err != nil {
		return checkouts.Attempt{}, fmt.Errorf("lock checkout buyer: %w", err)
	}
	ids := make([]string, 0, len(same))
	for _, target := range same {
		_, id := target.Kept()
		ids = append(ids, id)
	}
	var id, session, kind, target, plan, source, price, coupon string
	var at time.Time
	var processing bool
	err := db.QueryRowContext(ctx, `
        SELECT c.checkout_id::text, COALESCE(c.session_id,''), c.target_kind::text, c.target, c.plan::text,
            COALESCE(c.source,''), c.opened_at, COALESCE(c.price_id,''), COALESCE(c.coupon_id,''), p.id IS NOT NULL
        FROM checkouts c
        LEFT JOIN payments p ON p.checkout_id = c.checkout_id AND p.account_id = c.account_id
            AND p.target_kind = c.target_kind AND p.target = c.target AND p.plan = c.plan
            AND ((c.plan = 'week' AND (c.session_id IS NULL OR p.id = c.session_id)) OR
                 (c.plan IN ('month', 'year') AND left(p.id, 3) = 'in_'))
        LEFT JOIN renewals r ON r.id = p.subscription_id
        WHERE c.account_id = $1 AND c.target = ANY($2) AND (
            (p.id IS NULL AND c.expired_at IS NULL AND NOT EXISTS (
                SELECT 1 FROM stripe_events e WHERE e.checkout_id = c.checkout_id
                    AND e.session_id = c.session_id AND e.outcome IN ('expired', 'failed')))
            OR p.state = 'refused'
            OR (p.state = 'paid' AND NOT p.legacy_delivery AND (p.granted_at IS NULL OR
                ($3 AND c.plan <> 'week' AND (r.id IS NULL OR r.state = 'renewing')))))
        ORDER BY p.id IS NOT NULL DESC, c.opened_at DESC, c.checkout_id LIMIT 1
    `, uuid.UUID(buyer), pq.Array(ids), includeRenewals).Scan(&id, &session, &kind, &target, &plan, &source, &at, &price, &coupon, &processing)
	if errors.Is(err, sql.ErrNoRows) {
		return checkouts.Attempt{}, nil
	}
	if err != nil {
		return checkouts.Attempt{}, fmt.Errorf("read outstanding checkout: %w", err)
	}
	to, err := orders.TargetOf(orders.TargetKind(kind), target)
	if err != nil {
		return checkouts.Attempt{}, fmt.Errorf("read checkout target: %w", err)
	}
	order, err := orders.Resume(orders.CheckoutID(id), orders.Snapshot{
		Buyer: buyer, Plan: plans.Plan(plan), Target: to, AgreedAt: at.UTC(),
	}, orders.Source(source))
	if err != nil {
		return checkouts.Attempt{}, fmt.Errorf("restore checkout: %w", err)
	}
	return checkouts.Attempt{Order: order, Price: plans.PriceID(price), Coupon: plans.CouponID(coupon), Session: checkouts.SessionID(session), Processing: processing}, nil
}

func (s *Store) Reserve(ctx context.Context, attempt checkouts.Attempt) error {
	order := attempt.Order.TakeSnapshot()
	kind, target := order.Target.Kept()
	_, err := s.db.On(ctx).ExecContext(ctx, `
        INSERT INTO checkouts (checkout_id, account_id, plan, target_kind, target, source, opened_at, price_id, coupon_id)
        VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),$7,$8,NULLIF($9,''))
    `, string(attempt.Order.Checkout()), uuid.UUID(order.Buyer), string(order.Plan), string(kind), target, attempt.Order.Source().String(), order.AgreedAt.UTC(), attempt.Price.String(), attempt.Coupon.String())
	if err != nil {
		return fmt.Errorf("reserve checkout: %w", err)
	}
	return nil
}

// Bind publishes a single Stripe session. An old answer after a reservation was retired must never reach the buyer.
func (s *Store) Bind(ctx context.Context, id orders.CheckoutID, session checkouts.SessionID) error {
	var confirmed string
	err := s.db.On(ctx).QueryRowContext(ctx, `
        UPDATE checkouts SET session_id = $2 WHERE checkout_id = $1 AND expired_at IS NULL
            AND (session_id IS NULL OR session_id = $2) RETURNING session_id
    `, string(id), session.String()).Scan(&confirmed)
	if err != nil {
		return fmt.Errorf("attach checkout session: %w", err)
	}
	return nil
}

func (s *Store) Retire(ctx context.Context, attempt checkouts.Attempt, at time.Time) error {
	var retired string
	err := s.db.On(ctx).QueryRowContext(ctx, `
        UPDATE checkouts SET expired_at = COALESCE(expired_at, $3)
        WHERE checkout_id = $1 AND session_id IS NOT DISTINCT FROM NULLIF($2,'') AND account_id = $4
        RETURNING checkout_id::text
    `, string(attempt.Order.Checkout()), attempt.Session.String(), at.UTC(), uuid.UUID(attempt.Order.TakeSnapshot().Buyer)).Scan(&retired)
	if err != nil {
		return fmt.Errorf("retire checkout session: %w", err)
	}
	return nil
}

func (s *Store) Owns(ctx context.Context, buyer orders.AccountID, target orders.Target, id orders.CheckoutID) (bool, error) {
	kind, to := target.Kept()
	var own bool
	if err := s.db.On(ctx).QueryRowContext(ctx, `
        SELECT EXISTS(SELECT 1 FROM checkouts WHERE account_id = $1 AND target_kind = $2 AND target = $3 AND checkout_id = $4)
    `, uuid.UUID(buyer), string(kind), to, string(id)).Scan(&own); err != nil {
		return false, fmt.Errorf("read the buyer's checkout: %w", err)
	}
	return own, nil
}
