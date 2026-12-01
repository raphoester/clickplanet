package rpc_shop_sale_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales/rpc_shop_sale"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpletterhead"
)

type shop struct{ answer *shopv1.GetSaleResponse }

func (s shop) GetSale(context.Context, *connect.Request[shopv1.GetSaleRequest]) (*connect.Response[shopv1.GetSaleResponse], error) {
	return connect.NewResponse(s.answer), nil
}

var ends = time.Date(2026, 11, 30, 22, 59, 0, 0, time.UTC)

func TestTheShopsSaleIsTheMailsWithEachPlansPeriod(t *testing.T) {
	sale, err := rpc_shop_sale.New(shop{answer: &shopv1.GetSaleResponse{
		Plans: []*shopv1.PlanPrice{
			{Plan: shopv1.Plan_PLAN_WEEK, Amount: 400, Currency: "eur"},
			{Plan: shopv1.Plan_PLAN_YEAR, Amount: 6000, Currency: "eur", Renews: true},
		},
		Sale: &shopv1.Sale{PercentOff: 50, EndsAt: timestamppb.New(ends)},
	}}).Sale(t.Context())
	require.NoError(t, err)
	require.NotNil(t, sale)

	assert.Equal(t, uint32(50), sale.Percent())
	assert.True(t, sale.EndsAt().Equal(ends))
	assert.Equal(t, []cpletterhead.Plan{
		{Name: "1 week", Was: "€4.00", Now: "€2.00"}, {Name: "1 year", Was: "€60.00", Now: "€30.00"},
	}, sale.Look(ends.Add(-time.Hour)).Plans)
}

func TestNoSaleRunningIsNone(t *testing.T) {
	sale, err := rpc_shop_sale.New(shop{answer: &shopv1.GetSaleResponse{
		Plans: []*shopv1.PlanPrice{{Plan: shopv1.Plan_PLAN_WEEK, Amount: 400, Currency: "eur"}},
	}}).Sale(t.Context())
	require.NoError(t, err)
	assert.Nil(t, sale)
}
