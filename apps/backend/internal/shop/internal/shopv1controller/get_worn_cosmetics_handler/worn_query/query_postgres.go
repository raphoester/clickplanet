package worn_query

import (
	"context"
	"fmt"

	"github.com/lib/pq"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/cosmeticmessage"
)

type PostgresQuery struct{ DB cppg.Conn }

func (q PostgresQuery) Worn(ctx context.Context, accounts []orders.AccountID) (*shopv1.GetWornCosmeticsResponse, error) {
	ids := make([]string, 0, len(accounts))
	for _, a := range accounts {
		ids = append(ids, a.String())
	}
	rows, err := q.DB.On(ctx).QueryContext(ctx, `SELECT i.account_id,i.item_id,i.slot FROM cosmetic_items i
  LEFT JOIN cosmetic_orders o ON o.id=i.order_id
  WHERE i.worn AND (i.order_id IS NULL OR o.state='paid') AND i.account_id=ANY($1)
  ORDER BY i.account_id,i.slot`, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("read worn cosmetics: %w", err)
	}
	defer func() { _ = rows.Close() }()
	answer := &shopv1.GetWornCosmeticsResponse{}
	var current *shopv1.WornCosmetics
	for rows.Next() {
		var account string
		var i cosmetics.Item
		if err := rows.Scan(&account, &i.ItemID, &i.Slot); err != nil {
			return nil, fmt.Errorf("read worn cosmetic: %w", err)
		}
		if current == nil || current.GetAccountId() != account {
			current = &shopv1.WornCosmetics{AccountId: account}
			answer.Worn = append(answer.Worn, current)
		}
		item, err := cosmeticmessage.Item(i)
		if err != nil {
			return nil, fmt.Errorf("read worn item: %w", err)
		}
		current.Items = append(current.Items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read worn cosmetics: %w", err)
	}
	return answer, nil
}
