package postgres_wallet

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func (s Store) Pending(ctx context.Context, buyer orders.AccountID, same []orders.Target) (bool, error) {
	ids := make([]string, 0, len(same))
	for _, target := range same {
		_, id := target.Kept()
		if id != "" {
			ids = append(ids, id)
		}
	}
	var pending bool
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM wallet_orders
	WHERE account_id=$1 AND kind='spend' AND state='processing' AND (submission=ANY($2) OR flag=ANY($2)) AND livemode=$3)`,
		buyer.String(), pq.Array(ids), s.live).Scan(&pending); err != nil {
		return false, fmt.Errorf("read pending flag spends: %w", err)
	}
	return pending, nil
}

func lockSubmission(ctx context.Context, db cppg.Querier, submission string) error {
	if _, err := db.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 3))`, submission); err != nil {
		return fmt.Errorf("lock wallet submission: %w", err)
	}
	return nil
}

func (s Store) checkFlag(ctx context.Context, r wallet.Receipt, same []orders.Target) error {
	if !slices.Contains(same, r.Target) {
		return wallet.ErrInvalid
	}
	if submission := r.Target.Submission(); submission != "" {
		db := s.db.On(ctx)
		if err := lockSubmission(ctx, db, submission); err != nil {
			return err
		}
		var rejected bool
		if err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM wallet_rejections WHERE submission=$1 AND rejected_at>=$2)`,
			submission, r.AgreedAt).Scan(&rejected); err != nil {
			return fmt.Errorf("check submission rejection: %w", err)
		}
		if rejected {
			return wallet.ErrUnavailable
		}
	}
	pending, err := s.Pending(ctx, r.Buyer, same)
	if err != nil {
		return err
	}
	if pending {
		return wallet.ErrUnavailable
	}
	return nil
}

func (s Store) Rejected(ctx context.Context, submission string, at time.Time) ([]wallet.Delivery, error) {
	target, err := orders.ParseTarget(submission, "")
	if err != nil {
		return nil, wallet.ErrInvalid
	}
	var deliveries []wallet.Delivery
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		if err := lockSubmission(ctx, db, submission); err != nil {
			return err
		}
		_, err := db.ExecContext(ctx, `INSERT INTO wallet_rejections(submission,rejected_at) VALUES ($1,$2)
			ON CONFLICT (submission) DO UPDATE SET rejected_at=GREATEST(wallet_rejections.rejected_at,excluded.rejected_at)`,
			submission, at)
		if err != nil {
			return fmt.Errorf("remember submission rejection: %w", err)
		}
		// Commit every revocation job with the cutoff, before the first RPC.
		// Recovery must also retry delivered spends if Redis exhausts retries.
		rows, err := db.QueryContext(ctx, `UPDATE wallet_orders SET state='processing',revoking=true,
			check_at=LEAST(check_at,$2) WHERE submission=$1 AND agreed_at<=
			(SELECT rejected_at FROM wallet_rejections WHERE submission=$1)
			AND kind='spend' AND state IN ('processing','delivered') AND livemode=$3
			RETURNING id,account_id,sku,agreed_at`, submission, at, s.live)
		if err != nil {
			return fmt.Errorf("query rejected spends: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			d := wallet.Delivery{Target: target}
			var buyer uuid.UUID
			if err := rows.Scan(&d.ID, &buyer, &d.SKU, &d.AgreedAt); err != nil {
				return fmt.Errorf("scan rejected spend: %w", err)
			}
			d.Buyer = orders.AccountID(buyer)
			deliveries = append(deliveries, d)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("read rejected spends: %w", err)
		}
		return nil
	})
	return deliveries, err
}
