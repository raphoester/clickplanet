package postgres_wallet

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func (s Store) Receipt(ctx context.Context, buyer orders.AccountID, requestID string) (wallet.Receipt, error) {
	r := wallet.Receipt{Buyer: buyer, RequestID: requestID}
	var submission, flag string
	var expires sql.NullTime
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT id,sku,quantity,state,submission,flag,agreed_at,revoking,livemode,repair_day,repair_expires_at
	FROM wallet_orders WHERE kind='spend' AND account_id=$1 AND request_id=$2`, buyer.String(), requestID).
		Scan(&r.ID, &r.SKU, &r.Cost, &r.State, &submission, &flag, &r.AgreedAt, &r.Revoking, &r.LiveMode, &r.RepairDay, &expires)
	r.RepairExpiresAt = expires.Time
	if errors.Is(err, sql.ErrNoRows) {
		return r, wallet.ErrUnknown
	}
	if err != nil {
		return r, fmt.Errorf("read spend: %w", err)
	}
	if r.LiveMode != s.live {
		return wallet.Receipt{}, wallet.ErrMismatch
	}
	if submission != "" || flag != "" {
		r.Target, err = orders.ParseTarget(submission, flag)
		if err != nil {
			return r, fmt.Errorf("read spend target: %w", err)
		}
	}
	return r, nil
}

// Gifts and Shekel purchases are granted on insertion. Legacy items can
// instead be reservations for a payment still in flight.
func available(ctx context.Context, db cppg.Querier, buyer orders.AccountID, items []cosmetics.Item) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, string(item.ItemID))
	}
	var owned sql.NullBool
	if err := db.QueryRowContext(ctx, `SELECT bool_or(i.order_id IS NULL OR o.state='paid') FROM cosmetic_items i
	LEFT JOIN cosmetic_orders o ON o.id=i.order_id WHERE i.account_id=$1 AND i.item_id=ANY($2)`,
		buyer.String(), pq.Array(ids)).Scan(&owned); err != nil {
		return fmt.Errorf("check wallet cosmetic grant: %w", err)
	}
	if owned.Bool {
		return cosmetics.ErrOwned
	}
	if owned.Valid {
		return cosmetics.ErrReserved
	}
	return nil
}

// RepairPurchased also covers the interval between a debit and its delivery.
// Both funding and spending recheck it under the buyer lock.
func (s Store) RepairPurchased(ctx context.Context, buyer orders.AccountID, day string) (bool, error) {
	var purchased bool
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM wallet_orders WHERE account_id=$1 AND livemode=$2
		AND kind='spend' AND repair_day=$3 AND state IN ('processing','delivered'))`, buyer.String(), s.live, day).Scan(&purchased)
	if err != nil {
		return false, fmt.Errorf("check existing repair: %w", err)
	}
	return purchased, nil
}

func (s Store) checkRepair(ctx context.Context, buyer orders.AccountID, day string) error {
	if day == "" {
		return nil
	}
	purchased, err := s.RepairPurchased(ctx, buyer, day)
	if err != nil {
		return err
	}
	if purchased {
		return wallet.ErrUnavailable
	}
	return nil
}

func (s Store) Debit(ctx context.Context, r wallet.Receipt, offer wallet.Offer, same []orders.Target) (wallet.Receipt, error) {
	if r.LiveMode != s.live {
		return wallet.Receipt{}, wallet.ErrMismatch
	}
	var kept wallet.Receipt
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		if err := lockBuyer(ctx, db, r.Buyer); err != nil {
			return err
		}
		id, err := previous(ctx, db, r.Buyer, r.RequestID, "spend")
		if err != nil {
			return err
		}
		if id != "" {
			kept, err = s.Receipt(ctx, r.Buyer, r.RequestID)
			return err
		}
		if err := available(ctx, db, r.Buyer, offer.Items); err != nil {
			return err
		}
		if err := s.checkRepair(ctx, r.Buyer, r.RepairDay); err != nil {
			return err
		}
		if r.Target != (orders.Target{}) {
			if err := s.checkFlag(ctx, r, same); err != nil {
				return err
			}
		}
		balance, err := s.Balance(ctx, r.Buyer)
		if err != nil {
			return err
		}
		if balance < int64(r.Cost) {
			return wallet.ErrInsufficient
		}

		var items sql.NullString
		if len(offer.Items) > 0 {
			encoded, err := json.Marshal(offer.Items)
			if err != nil {
				return fmt.Errorf("encode permanent items: %w", err)
			}
			items = sql.NullString{String: string(encoded), Valid: true}
		}
		_, err = db.ExecContext(ctx, `INSERT INTO wallet_orders
		(id,account_id,request_id,kind,quantity,sku,agreed_at,items,submission,flag,state,check_at,livemode,repair_day,repair_expires_at)
		VALUES ($1,$2,$3,'spend',$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
			r.ID, r.Buyer.String(), r.RequestID, r.Cost, r.SKU, r.AgreedAt, items, r.Target.Submission(), r.Target.Flag(),
			r.State, r.AgreedAt.Add(time.Minute), r.LiveMode, r.RepairDay, sql.NullTime{Time: r.RepairExpiresAt, Valid: r.RepairDay != ""})
		if err != nil {
			return fmt.Errorf("record wallet spend: %w", err)
		}
		if err := remember(ctx, db, r.Buyer, r.RequestID, r.ID); err != nil {
			return err
		}
		if err := post(ctx, db, r.ID, "spend", -int64(r.Cost), r.AgreedAt); err != nil {
			return err
		}
		if items.Valid {
			_, err = db.ExecContext(ctx, `INSERT INTO cosmetic_items(account_id,item_id,slot,wallet_order_id)
			SELECT $1,item_id,slot,$2 FROM jsonb_to_recordset($3) AS items(item_id text,slot text)`, r.Buyer.String(), r.ID, items)
			if err != nil {
				return fmt.Errorf("grant wallet items: %w", err)
			}
		}
		kept = r
		return nil
	})
	return kept, err
}

func (s Store) Finish(ctx context.Context, d wallet.Delivery, state wallet.State, at time.Time) error {
	return s.finish(ctx, d, state, at, false)
}

func (s Store) Restore(ctx context.Context, d wallet.Delivery, at time.Time) error {
	return s.finish(ctx, d, wallet.Refunded, at, true)
}

// A rejection switches a processing or delivered order to revocation. Neither
// a late grant nor a late refusal can then bypass acknowledgement of TakeBack.
func (s Store) finish(ctx context.Context, d wallet.Delivery, state wallet.State, at time.Time, revoking bool) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		if err := lockBuyer(ctx, db, d.Buyer); err != nil {
			return err
		}
		var cost int64
		err := db.QueryRowContext(ctx, `UPDATE wallet_orders SET state=$3,revoking=false WHERE id=$1 AND account_id=$2
		AND kind='spend' AND items IS NULL AND state='processing' AND revoking=$4 AND livemode=$5
		RETURNING quantity`, d.ID, d.Buyer.String(), state, revoking, s.live).Scan(&cost)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("finish wallet spend: %w", err)
		}
		if state == wallet.Refunded {
			return post(ctx, db, d.ID, "refund", cost, at)
		}
		return nil
	})
}
