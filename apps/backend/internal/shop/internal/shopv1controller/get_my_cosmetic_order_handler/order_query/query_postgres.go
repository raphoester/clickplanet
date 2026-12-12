package order_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/cosmeticmessage"
)

type PostgresQuery struct{ DB cppg.Conn }

func (q PostgresQuery) Mine(ctx context.Context, buyer orders.AccountID, id cosmetics.OrderID) (*shopv1.CosmeticOrder, error) {
	order, err := cosmeticmessage.Order(q.DB.On(ctx).QueryRowContext(ctx, `SELECT `+cosmeticmessage.Columns+`, o.items
  FROM cosmetic_orders o WHERE account_id=$1 AND id=$2`, buyer.String(), id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, cosmetics.ErrUnknown
	}
	if err != nil {
		return nil, fmt.Errorf("read buyer's order: %w", err)
	}
	return order, nil
}
