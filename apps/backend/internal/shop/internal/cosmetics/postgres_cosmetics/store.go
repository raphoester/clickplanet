package postgres_cosmetics

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

type Store struct{ db cppg.Conn }

func New(db cppg.Conn) Store { return Store{db: db} }

var _ cosmetics.Store = Store{}

const orderColumns = `SELECT id, account_id, product_id, items, price_id, amount, currency, country, season,
 starts_at, ends_at, agreed_at, source, state, COALESCE(session_id, ''), COALESCE(intent, ''), paid_at FROM cosmetic_orders `

func scanned(row *sql.Row) (cosmetics.Order, error) {
	var o cosmetics.Order
	var buyer uuid.UUID
	var items []byte
	var starts, ends, paid sql.NullTime
	p := &o.Offer
	err := row.Scan(&o.ID, &buyer, &p.ProductID, &items, &p.PriceID, &p.Amount, &p.Currency, &p.Country, &p.Season,
		&starts, &ends, &o.AgreedAt, &o.Source, &o.State, &o.Session, &o.Intent, &paid)
	if errors.Is(err, sql.ErrNoRows) {
		return o, cosmetics.ErrUnknown
	}
	if err != nil {
		return o, fmt.Errorf("read cosmetic order: %w", err)
	}
	if err := json.Unmarshal(items, &p.Items); err != nil {
		return o, fmt.Errorf("decode cosmetic items: %w", err)
	}
	p.StartsAt, p.EndsAt = starts.Time, ends.Time
	o.Buyer = orders.AccountID(buyer)
	o.PaidAt = paid.Time
	return o, nil
}

func (s Store) Order(ctx context.Context, id cosmetics.OrderID) (cosmetics.Order, error) {
	return scanned(s.db.On(ctx).QueryRowContext(ctx, orderColumns+`WHERE id=$1`, id))
}

func (s Store) withBuyer(ctx context.Context, buyer orders.AccountID, do func(context.Context, cppg.Querier) error) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		db := s.db.On(ctx)
		if _, err := db.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, buyer.String()); err != nil {
			return fmt.Errorf("lock cosmetic collection: %w", err)
		}
		return do(ctx, db)
	})
}

func (s Store) Reserve(ctx context.Context, proposed cosmetics.Order) (cosmetics.Order, error) {
	var reserved cosmetics.Order
	err := s.withBuyer(ctx, proposed.Buyer, func(ctx context.Context, db cppg.Querier) error {
		buyer, p := proposed.Buyer.String(), proposed.Offer
		open, err := scanned(db.QueryRowContext(ctx, orderColumns+`WHERE account_id=$1 AND product_id=$2
   AND state IN ('pending','processing')`, buyer, p.ProductID))
		if err == nil {
			if !open.Offer.SameTerms(p) {
				return cosmetics.ErrReserved
			}
			reserved = open
			return nil
		}
		if !errors.Is(err, cosmetics.ErrUnknown) {
			return err
		}

		ids := make([]string, 0, len(p.Items))
		for _, i := range p.Items {
			ids = append(ids, string(i.ItemID))
		}
		var owned sql.NullBool
		if err := db.QueryRowContext(ctx, `SELECT bool_or(o.state='paid') FROM cosmetic_items i
   JOIN cosmetic_orders o ON o.id=i.order_id WHERE i.account_id=$1 AND i.item_id=ANY($2)`,
			buyer, pq.Array(ids)).Scan(&owned); err != nil {
			return fmt.Errorf("check cosmetic ownership: %w", err)
		}
		if owned.Bool {
			return cosmetics.ErrOwned
		}
		if owned.Valid {
			return cosmetics.ErrReserved
		}

		items, err := json.Marshal(p.Items)
		if err != nil {
			return fmt.Errorf("encode cosmetic items: %w", err)
		}
		_, err = db.ExecContext(ctx, `INSERT INTO cosmetic_orders
   (id,account_id,product_id,items,price_id,amount,currency,country,season,starts_at,ends_at,agreed_at,source,state,check_at)
   VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,'pending',$14)`,
			proposed.ID, buyer, p.ProductID, string(items), p.PriceID, p.Amount, p.Currency, p.Country, p.Season,
			sql.NullTime{Time: p.StartsAt, Valid: !p.StartsAt.IsZero()}, sql.NullTime{Time: p.EndsAt, Valid: !p.EndsAt.IsZero()},
			proposed.AgreedAt, proposed.Source, proposed.ExpiresAt())
		if err != nil {
			return fmt.Errorf("reserve cosmetic order: %w", err)
		}
		_, err = db.ExecContext(ctx, `INSERT INTO cosmetic_items(account_id,item_id,slot,order_id)
   SELECT $1,item_id,slot,$2 FROM jsonb_to_recordset($3) AS items(item_id text,slot text)`, buyer, proposed.ID, string(items))
		if err != nil {
			return fmt.Errorf("reserve cosmetic items: %w", err)
		}
		reserved = proposed
		return nil
	})
	return reserved, err
}

func (s Store) Bind(ctx context.Context, id cosmetics.OrderID, session checkouts.SessionID, at time.Time) error {
	var bound string
	err := s.db.On(ctx).QueryRowContext(ctx, `UPDATE cosmetic_orders SET session_id=$2,
  opened_at=COALESCE(opened_at,$3),check_at=$4 WHERE id=$1 AND state='pending'
  AND (session_id IS NULL OR session_id=$2) RETURNING session_id`, id, session, at, at.Add(2*time.Minute)).Scan(&bound)
	if errors.Is(err, sql.ErrNoRows) {
		return cosmetics.ErrMismatch
	}
	if err != nil {
		return fmt.Errorf("save cosmetic session: %w", err)
	}
	return nil
}

func (s Store) Equip(ctx context.Context, buyer orders.AccountID, slot cosmetics.Slot, item cosmetics.ItemID) error {
	return s.withBuyer(ctx, buyer, func(ctx context.Context, db cppg.Querier) error {
		if _, err := db.ExecContext(ctx, `UPDATE cosmetic_items SET worn=false WHERE account_id=$1 AND slot=$2 AND worn`,
			buyer.String(), slot); err != nil {
			return fmt.Errorf("clear cosmetic slot: %w", err)
		}
		if item == "" {
			return nil
		}
		var equipped string
		err := db.QueryRowContext(ctx, `UPDATE cosmetic_items i SET worn=true FROM cosmetic_orders o
   WHERE i.order_id=o.id AND o.state='paid' AND i.account_id=$1 AND i.slot=$2 AND i.item_id=$3
   RETURNING i.item_id`, buyer.String(), slot, item).Scan(&equipped)
		if errors.Is(err, sql.ErrNoRows) {
			return cosmetics.ErrNotOwned
		}
		if err != nil {
			return fmt.Errorf("equip cosmetic item: %w", err)
		}
		return nil
	})
}

const needsConfirmation = `(state IN ('pending','processing') OR (state='reversed' AND paid_at IS NULL))`

func (s Store) Due(ctx context.Context, at time.Time) ([]cosmetics.OrderID, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `UPDATE cosmetic_orders SET check_at=$2
  WHERE id IN (SELECT id FROM cosmetic_orders WHERE `+needsConfirmation+` AND check_at<=$1
  ORDER BY check_at LIMIT 32 FOR UPDATE SKIP LOCKED) RETURNING id`, at, at.Add(10*time.Minute))
	if err != nil {
		return nil, fmt.Errorf("claim cosmetic orders for recovery: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var ids []cosmetics.OrderID
	for rows.Next() {
		var id cosmetics.OrderID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("read outstanding cosmetic order: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read outstanding cosmetic orders: %w", err)
	}
	return ids, nil
}
