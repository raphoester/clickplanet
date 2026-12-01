// Package rpc_shop_sale asks the shop the sale that runs, in the shop's words.
package rpc_shop_sale

import (
	"context"
	"fmt"
	"strings"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
)

type Shop interface {
	GetSale(context.Context, *connect.Request[shopv1.GetSaleRequest]) (*connect.Response[shopv1.GetSaleResponse], error)
}

func New(shop Shop) Reader {
	return Reader{shop: shop}
}

type Reader struct {
	shop Shop
}

var _ sales.Reader = Reader{}

func (r Reader) Sale(ctx context.Context) (*sales.Sale, error) {
	answer, err := r.shop.GetSale(ctx, connect.NewRequest(&shopv1.GetSaleRequest{}))
	if err != nil {
		return nil, fmt.Errorf("failed to ask the shop for its sale: %w", err)
	}
	if answer.Msg.Sale == nil {
		return nil, nil //nolint:nilnil // no sale runs.
	}
	plans := make([]sales.Plan, 0, len(answer.Msg.GetPlans()))
	for _, plan := range answer.Msg.GetPlans() {
		plans = append(plans, sales.Plan{
			Period:   strings.ToLower(strings.TrimPrefix(plan.GetPlan().String(), "PLAN_")),
			Amount:   plan.GetAmount(),
			Currency: plan.GetCurrency(),
		})
	}
	sale := sales.New(answer.Msg.GetSale().GetPercentOff(), answer.Msg.GetSale().GetEndsAt().AsTime(), plans...)
	return &sale, nil
}
