package funnel_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/postgres_checkout_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_source_funnel_handler/funnel_query"
)

var (
	at    = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	buyer = orders.AccountID{15: 1}
)

const (
	first  orders.Source = "mail:e1856fcf-a624-4763-b17c-ee36620bafc7"
	second orders.Source = "mail:67a7dec1-69c9-440c-a492-f2b28f6c3a86"
	never  orders.Source = "mail:00000000-0000-0000-0000-000000000009"
)

func TestEachSourceAskedReadsItsPagesOpenedAndPaidInTheOrderAsked(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "shop", migrations.FS)
	opened, paid := postgres_checkout_store.New(db), postgres_payment_store.New(db)
	target, err := orders.ParseTarget("00000000-0000-0000-0000-000000000001", "")
	require.NoError(t, err)
	for i, page := range []struct {
		session checkouts.SessionID
		source  orders.Source
	}{{"cs_1", first}, {"cs_2", first}, {"cs_3", second}, {"cs_4", ""}} {
		require.NoError(t, opened.Save(t.Context(), checkouts.Legacy(checkouts.Page{Session: page.session}, target,
			page.source, at.Add(time.Duration(i)*time.Minute))))
	}
	pay := func(id payments.PaymentID, intent payments.IntentID, plan plans.Plan, source orders.Source) payments.Payment {
		payment, _, err := payments.Pay(payments.Charged{
			ID: id, Order: payments.TestOrder(buyer, plan, at), Intent: intent, Amount: 400, Currency: "eur", At: at,
			Source: source,
		})
		require.NoError(t, err)
		require.NoError(t, paid.Save(t.Context(), payment))
		return payment
	}
	// The first source's second page is paid, then refunded in full: the mail still brought a payment.
	refunded := pay("cs_2", "pi_2", plans.Week, first)
	taken, _, _ := refunded.TakenBack(at.Add(time.Hour))
	require.NoError(t, paid.Save(t.Context(), taken))
	// The second source's month: its first invoice pays the page, its renewal pays none.
	pay("in_1", "pi_3", plans.Month, second)
	pay("in_2", "pi_4", plans.Month, "")
	// A page with no source, paid: counted under none.
	pay("cs_4", "pi_5", plans.Week, "")

	read, err := funnel_query.NewPostgresQuery(db, nil).Funnel(t.Context(), []orders.Source{second, never, first})
	require.NoError(t, err)

	got := make([][3]any, 0, len(read.GetFunnels()))
	for _, funnel := range read.GetFunnels() {
		got = append(got, [3]any{funnel.GetSource(), funnel.GetOpened(), funnel.GetPaid()})
	}
	assert.Equal(t, [][3]any{
		{second.String(), uint32(1), uint32(1)},
		{never.String(), uint32(0), uint32(0)},
		{first.String(), uint32(2), uint32(1)},
	}, got)
	assert.IsType(t, &shopv1.GetSourceFunnelResponse{}, read)
}
