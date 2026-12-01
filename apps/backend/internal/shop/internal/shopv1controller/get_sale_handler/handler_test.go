package get_sale_handler_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_sale_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/list_plans_handler"
)

var (
	starts = time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	ends   = time.Date(2026, 11, 30, 22, 59, 0, 0, time.UTC)
)

// A mail tells the sale the page tells: in it, out of it, and with no shop at all.
func TestPromoIsToldThePlansAndTheSaleThePageIs(t *testing.T) {
	sale, err := plans.SaleSnapshot{Coupon: "BLACKFRIDAY2026", PercentOff: 50, From: starts, Until: ends}.Restore()
	require.NoError(t, err)
	priced, err := plans.NewCatalog(sale,
		plans.Price{Plan: plans.Week, ID: "price_week", Amount: 400, Currency: "eur"},
		plans.Price{Plan: plans.Month, ID: "price_month", Amount: 1000, Currency: "eur"},
		plans.Price{Plan: plans.Year, ID: "price_year", Amount: 6000, Currency: "eur"},
	)
	require.NoError(t, err)

	for name, shop := range map[string]struct {
		catalog plans.Catalog
		at      time.Time
		sale    bool
	}{
		"in the sale":     {catalog: priced, at: starts, sale: true},
		"at its end":      {catalog: priced, at: ends},
		"the shop is off": {catalog: plans.Catalog{}, at: starts},
	} {
		t.Run(name, func(t *testing.T) {
			page := list_plans_handler.New(shop.catalog, cptime.NewFixedClock(shop.at))
			listed, err := page.ListPlans(t.Context(), connect.NewRequest(&shopv1.ListPlansRequest{}))
			require.NoError(t, err)

			told, err := get_sale_handler.New(page).GetSale(t.Context(), connect.NewRequest(&shopv1.GetSaleRequest{}))
			require.NoError(t, err)

			assert.True(t, proto.Equal(&shopv1.GetSaleResponse{Plans: listed.Msg.GetPlans(), Sale: listed.Msg.Sale},
				told.Msg), "got %v", told.Msg)
			assert.Equal(t, shop.sale, told.Msg.Sale != nil)
		})
	}
}
