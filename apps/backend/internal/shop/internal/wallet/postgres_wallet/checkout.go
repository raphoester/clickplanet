package postgres_wallet

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

const topUpColumns = `SELECT id,account_id,request_id,quantity,cents,sku,agreed_at,source,state,
 COALESCE(session_id,''),COALESCE(intent,''),paid_at,refunded_cents,livemode,tax_code,local_payments,
 payment_method::text,buyer_country,COALESCE(list_cents,0),COALESCE(sale_percent_off,0),repair_day
 FROM wallet_orders WHERE kind='topup' `

func (s Store) readOrder(row *sql.Row) (wallet.TopUp, error) {
	var o wallet.TopUp
	var buyer uuid.UUID
	var paid sql.NullTime
	var method string
	err := row.Scan(&o.ID, &buyer, &o.RequestID, &o.Quote.Quantity, &o.Quote.Cents, &o.SKU, &o.AgreedAt, &o.Source,
		&o.State, &o.Session, &o.Intent, &paid, &o.RefundedCents, &o.LiveMode, &o.TaxCode, &o.LocalPayments,
		&method, &o.Country, &o.ListCents, &o.PercentOff, &o.RepairDay)
	if errors.Is(err, sql.ErrNoRows) {
		return o, wallet.ErrUnknown
	}
	if err != nil {
		return o, fmt.Errorf("read wallet order: %w", err)
	}
	if o.LiveMode != s.live {
		return wallet.TopUp{}, wallet.ErrMismatch
	}
	o.Method, err = parseMethod(method)
	if err != nil {
		return wallet.TopUp{}, err
	}
	o.Buyer = orders.AccountID(buyer)
	o.PaidAt = paid.Time
	return o, nil
}

func (s Store) Order(ctx context.Context, id wallet.ID) (wallet.TopUp, error) {
	return s.readOrder(s.db.On(ctx).QueryRowContext(ctx, topUpColumns+`AND id=$1`, id))
}

func previous(ctx context.Context, db cppg.Querier, buyer orders.AccountID, requestID, kind string) (wallet.ID, error) {
	var id wallet.ID
	var oldKind string
	err := db.QueryRowContext(ctx, `SELECT r.order_id,o.kind FROM wallet_requests r JOIN wallet_orders o ON o.id=r.order_id
	WHERE r.account_id=$1 AND r.request_id=$2`, buyer.String(), requestID).Scan(&id, &oldKind)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("check wallet request: %w", err)
	}
	if oldKind != kind {
		return "", wallet.ErrMismatch
	}
	return id, nil
}

func (s Store) Reserve(ctx context.Context, o wallet.TopUp, offer wallet.Offer, tariff wallet.Tariff) (wallet.TopUp, error) {
	if o.LiveMode != s.live || !o.Method.Known() || (o.Method.Provider() == wallet.Stripe && s.live && o.TaxCode == "") {
		return wallet.TopUp{}, wallet.ErrMismatch
	}
	var kept wallet.TopUp
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		if err := lockBuyer(ctx, db, o.Buyer); err != nil {
			return err
		}
		id, err := previous(ctx, db, o.Buyer, o.RequestID, "topup")
		if err != nil {
			return err
		}
		if id != "" {
			kept, err = s.Order(ctx, id)
			if err != nil {
				return err
			}
			if kept.Quote != o.Quote || kept.SKU != o.SKU || kept.Method != o.Method || kept.PercentOff != o.PercentOff || kept.RepairDay != o.RepairDay {
				return wallet.ErrMismatch
			}
			if kept.State != wallet.Pending {
				return nil
			}
		}
		if err := o.Validate(offer, tariff); err != nil {
			return err
		}
		if err := s.checkRepair(ctx, o.Buyer, o.RepairDay); err != nil {
			return err
		}
		if o.SKU != "" {
			balance, err := s.Balance(ctx, o.Buyer)
			if err != nil {
				return err
			}
			if !tariff.Covers(o.Quote, offer.Cost, balance) {
				return wallet.ErrUnavailable
			}
			if err := available(ctx, db, o.Buyer, offer.Items); err != nil {
				return err
			}
		}

		if id != "" {
			return nil
		}

		// Different tabs may choose the same pack with different UUIDs. Keep
		// both keys, and preserve the original checkout and attribution.
		err = wallet.ErrUnknown
		if o.Method == wallet.Card {
			kept, err = s.readOrder(db.QueryRowContext(ctx, topUpColumns+`AND account_id=$1 AND quantity=$2 AND cents=$3
			AND sku=$4 AND state IN ('pending','processing') AND payment_method='card' AND COALESCE(sale_percent_off,0)=$5 AND repair_day=$6`,
				o.Buyer.String(), o.Quote.Quantity, o.Quote.Cents, o.SKU, int64(o.PercentOff), o.RepairDay))
		}
		if errors.Is(err, wallet.ErrUnknown) {
			_, err = db.ExecContext(ctx, `INSERT INTO wallet_orders
			(id,account_id,request_id,kind,quantity,cents,sku,agreed_at,source,state,check_at,livemode,tax_code,local_payments,
			payment_method,buyer_country,list_cents,sale_percent_off,repair_day)
			VALUES ($1,$2,$3,'topup',$4,$5,$6,$7,$8,'pending',$9,$10,$11,$12,$13::wallet_payment_method,$14,
			NULLIF($15,0),NULLIF($16,0),$17)`,
				o.ID, o.Buyer.String(), o.RequestID, o.Quote.Quantity, o.Quote.Cents, o.SKU, o.AgreedAt, o.Source,
				o.ExpiresAt(), o.LiveMode, o.TaxCode, o.LocalPayments, methodName(o.Method), o.Country,
				int64(o.ListCents), int64(o.PercentOff), o.RepairDay)
			kept = o
		}
		if err != nil {
			return fmt.Errorf("reserve wallet checkout: %w", err)
		}
		return remember(ctx, db, o.Buyer, o.RequestID, kept.ID)
	})
	return kept, err
}

func (s Store) Bind(ctx context.Context, o wallet.TopUp, at time.Time) error {
	if o.LiveMode != s.live || o.Session == "" || !at.Before(o.ExpiresAt()) ||
		(o.Method.Provider() == wallet.Xsolla) != wallet.IsXsollaOrderID(o.Session.String()) {
		return wallet.ErrMismatch
	}
	var id wallet.ID
	err := s.db.On(ctx).QueryRowContext(ctx, `UPDATE wallet_orders SET session_id=$2,check_at=$3
	WHERE kind='topup' AND id=$1 AND state='pending' AND (session_id IS NULL OR session_id=$2)
	AND livemode=$4 AND tax_code=$5 AND local_payments=$6 AND payment_method=$7::wallet_payment_method RETURNING id`,
		o.ID, o.Session, at.Add(2*time.Minute), s.live, o.TaxCode, o.LocalPayments, methodName(o.Method)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return wallet.ErrMismatch
	}
	if err != nil {
		return fmt.Errorf("bind top-up session: %w", err)
	}
	return nil
}

func methodName(method wallet.Method) string {
	if method == wallet.Card {
		return "card"
	}
	return string(method)
}

func parseMethod(value string) (wallet.Method, error) {
	method := wallet.Method(value)
	if value == "card" {
		method = wallet.Card
	}
	if value == "" || !method.Known() {
		return wallet.Card, wallet.ErrMismatch
	}
	return method, nil
}
