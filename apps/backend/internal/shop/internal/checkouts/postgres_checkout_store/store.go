package postgres_checkout_store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ checkouts.Store = (*Store)(nil)

func (s *Store) Save(ctx context.Context, checkout checkouts.Checkout) error {
	kept := checkout.TakeSnapshot()
	kind, target := kept.Target.Kept()
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO checkouts (session_id, target_kind, target, source, opened_at, checkout_id, account_id, plan)
		VALUES ($1, $2::target_kind, $3, NULLIF($4, ''), $5, NULLIF($6, '')::uuid, $7, NULLIF($8, '')::plan)
		ON CONFLICT (session_id) DO NOTHING
	`, kept.Session.String(), string(kind), target, kept.Source.String(), kept.OpenedAt.UTC(),
		string(kept.ID), uuid.NullUUID{UUID: uuid.UUID(kept.Buyer), Valid: kept.ID != ""}, string(kept.Plan)); err != nil {
		return fmt.Errorf("failed to keep the checkout %s: %w", kept.Session, err)
	}
	return nil
}

func (s *Store) OfTarget(ctx context.Context, target orders.Target) ([]checkouts.Checkout, error) {
	kind, id := target.Kept()
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT session_id, COALESCE(source, ''), opened_at, COALESCE(checkout_id::text, ''),
			account_id, COALESCE(plan::text, '') FROM checkouts
		WHERE target_kind = $1::target_kind AND target = $2 AND session_id IS NOT NULL
		ORDER BY opened_at, session_id
	`, string(kind), id)
	if err != nil {
		return nil, fmt.Errorf("failed to read the checkouts of %s: %w", id, err)
	}
	var opened []checkouts.Checkout
	for rows.Next() {
		kept := checkouts.Snapshot{Target: target}
		var session, source, ref, plan string
		var buyer uuid.NullUUID
		if err := rows.Scan(&session, &source, &kept.OpenedAt, &ref, &buyer, &plan); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("failed to read a checkout of %s: %w", id, err)
		}
		if ref != "" {
			kept.ID, kept.Plan = orders.CheckoutID(ref), plans.Plan(plan)
			kept.Buyer = orders.AccountID(buyer.UUID)
		}
		kept.Session, kept.Source, kept.OpenedAt = checkouts.SessionID(session), orders.Source(source), kept.OpenedAt.UTC()
		checkout, err := kept.Restore()
		if err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("failed to restore a checkout kept: %w", err)
		}
		opened = append(opened, checkout)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, fmt.Errorf("failed to read the checkouts of %s: %w", id, err)
	}
	return opened, nil
}

func (s *Store) Remove(ctx context.Context, target orders.Target, at time.Time) error {
	kind, id := target.Kept()
	if _, err := s.db.On(ctx).ExecContext(ctx, `INSERT INTO flag_removals(target_kind,target,removed_at)
		VALUES ($1,$2,$3) ON CONFLICT (target_kind,target) DO UPDATE
		SET removed_at=GREATEST(flag_removals.removed_at, EXCLUDED.removed_at)`, string(kind), id, at); err != nil {
		return fmt.Errorf("keep flag removal: %w", err)
	}
	return nil
}

func (s *Store) Removed(ctx context.Context, order orders.Snapshot) (bool, error) {
	kind, id := order.Target.Kept()
	var removed bool
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM flag_removals
		WHERE target_kind=$1 AND target=$2 AND removed_at >= $3)`, string(kind), id, order.AgreedAt).Scan(&removed); err != nil {
		return false, fmt.Errorf("check flag removal: %w", err)
	}
	return removed, nil
}
