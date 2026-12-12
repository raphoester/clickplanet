package inventory_query

import (
	"context"
	"fmt"
	"slices"

	"github.com/lib/pq"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/cosmeticmessage"
)

type PostgresQuery struct{ DB cppg.Conn }

func (q PostgresQuery) Mine(ctx context.Context, buyer orders.AccountID) (*shopv1.GetMyCosmeticsResponse, error) {
	rows, err := q.DB.On(ctx).QueryContext(ctx, `SELECT `+cosmeticmessage.Columns+`,
  CASE WHEN o.state='paid' THEN COALESCE(
    jsonb_agg(jsonb_build_object('item_id',i.item_id,'slot',i.slot) ORDER BY i.item_id)
      FILTER (WHERE i.item_id IS NOT NULL), '[]')
    ELSE o.items END,
  array_agg(i.item_id) FILTER (WHERE i.worn)
  FROM cosmetic_orders o LEFT JOIN cosmetic_items i ON i.order_id=o.id AND o.state='paid'
  WHERE o.account_id=$1 AND o.state IN ('paid','pending','processing')
  GROUP BY o.id
  ORDER BY o.agreed_at,o.id`, buyer.String())
	if err != nil {
		return nil, fmt.Errorf("read inventory: %w", err)
	}
	defer func() { _ = rows.Close() }()
	answer := &shopv1.GetMyCosmeticsResponse{}
	for rows.Next() {
		var worn []string
		order, err := cosmeticmessage.Order(rows, pq.Array(&worn))
		if err != nil {
			return nil, fmt.Errorf("read inventory order: %w", err)
		}
		if order.GetState() != shopv1.CosmeticOrderState_COSMETIC_ORDER_STATE_PAID {
			answer.PendingOrders = append(answer.PendingOrders, order)
			continue
		}
		for _, item := range order.GetOffer().GetItems() {
			answer.Owned = append(answer.Owned, item)
			if slices.Contains(worn, item.GetItemId()) {
				answer.Worn = append(answer.Worn, item)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read cosmetic inventory: %w", err)
	}
	return answer, nil
}
