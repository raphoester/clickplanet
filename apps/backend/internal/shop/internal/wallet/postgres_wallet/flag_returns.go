package postgres_wallet

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func (s Store) ReturnSpend(ctx context.Context, id wallet.ID, w wallet.Withdrawal) error {
	if err := s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		var buyer uuid.UUID
		err := db.QueryRowContext(ctx, `SELECT account_id FROM wallet_orders WHERE id=$1 AND livemode=$2
            AND kind='spend' AND (submission=$3 OR flag=NULLIF($4,''))`, id, s.live, w.Submission.Submission(), w.Flag.Flag()).Scan(&buyer)
		if errors.Is(err, sql.ErrNoRows) {
			return wallet.ErrUnknown
		}
		if err != nil {
			return fmt.Errorf("read flag buyer: %w", err)
		}
		if err := lockBuyer(ctx, db, orders.AccountID(buyer)); err != nil {
			return err
		}
		_, err = db.ExecContext(ctx, `WITH returned AS (
            UPDATE wallet_orders SET state='refunded'
            WHERE id=$1 AND state IN ('processing','delivered') AND NOT revoking
            RETURNING id,account_id,quantity
        )
        INSERT INTO wallet_entries(account_id,order_id,reason,delta,recorded_at)
        SELECT account_id,id,'flag_withdrawn',quantity,$2 FROM returned
        ON CONFLICT DO NOTHING`, id, w.At)
		if err != nil {
			return fmt.Errorf("restore flag spend: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("return Shekels: %w", err)
	}
	return nil
}

func (s Store) CreditDirect(ctx context.Context, p payments.Snapshot, amount uint32, at time.Time) error {
	if p.LiveMode == nil || *p.LiveMode != s.live {
		return wallet.ErrMismatch
	}
	db := s.db.On(ctx)
	if err := lockBuyer(ctx, db, p.Order.Buyer); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO wallet_direct_returns(payment_id,reason,delta,recorded_at)
        VALUES ($1,'flag_withdrawn',$2,$3) ON CONFLICT (payment_id) DO NOTHING`, p.ID, amount, at); err != nil {
		return fmt.Errorf("credit direct purchase: %w", err)
	}
	return nil
}
