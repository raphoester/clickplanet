package inventory_query

import (
	"context"
	"fmt"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/cosmeticmessage"
)

type PostgresQuery struct{ DB cppg.Conn }

func (q PostgresQuery) Mine(ctx context.Context, buyer orders.AccountID) (*shopv1.GetMyCosmeticsResponse, error) {
	answer := &shopv1.GetMyCosmeticsResponse{}
	err := q.DB.InTx(ctx, func(ctx context.Context) error {
		db := q.DB.On(ctx)
		// A checkout settling between reads must appear either pending or owned.
		if _, err := db.ExecContext(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ, READ ONLY"); err != nil {
			return fmt.Errorf("start inventory snapshot: %w", err)
		}
		if err := grants(ctx, db, buyer, answer); err != nil {
			return err
		}
		return pending(ctx, db, buyer, answer)
	})
	if err != nil {
		return nil, fmt.Errorf("read inventory: %w", err)
	}
	return answer, nil
}

func grants(ctx context.Context, db cppg.Querier, buyer orders.AccountID, answer *shopv1.GetMyCosmeticsResponse) error {
	rows, err := db.QueryContext(ctx, `SELECT i.item_id,i.slot,i.worn
  FROM cosmetic_items i LEFT JOIN cosmetic_orders o ON o.id=i.order_id
  WHERE i.account_id=$1 AND (i.order_id IS NULL OR o.state='paid')
  ORDER BY o.agreed_at,o.id,i.item_id`, buyer.String())
	if err != nil {
		return fmt.Errorf("read cosmetic grants: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var i cosmetics.Item
		var worn bool
		if err := rows.Scan(&i.ItemID, &i.Slot, &worn); err != nil {
			return fmt.Errorf("read cosmetic grant: %w", err)
		}
		item, err := cosmeticmessage.Item(i)
		if err != nil {
			return fmt.Errorf("read granted item: %w", err)
		}
		answer.Owned = append(answer.Owned, item)
		if worn {
			answer.Worn = append(answer.Worn, item)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read cosmetic grants: %w", err)
	}
	return nil
}

func pending(ctx context.Context, db cppg.Querier, buyer orders.AccountID, answer *shopv1.GetMyCosmeticsResponse) error {
	rows, err := db.QueryContext(ctx, `SELECT `+cosmeticmessage.Columns+`, o.items
  FROM cosmetic_orders o WHERE o.account_id=$1 AND o.state IN ('pending','processing')
  ORDER BY o.agreed_at,o.id`, buyer.String())
	if err != nil {
		return fmt.Errorf("read pending cosmetic orders: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		order, err := cosmeticmessage.Order(rows)
		if err != nil {
			return fmt.Errorf("read pending cosmetic order: %w", err)
		}
		answer.PendingOrders = append(answer.PendingOrders, order)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read pending cosmetic orders: %w", err)
	}
	return nil
}
