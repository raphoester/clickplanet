package report_query_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/commerce/postgres_inputs"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/commerce/usecases/save_inputs_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics/postgres_cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_commerce_report_handler/report_query"
)

var start = time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)

func TestPaidMonthCountsAccountsAcrossCurrenciesAndKeepsReversalsWithTheirCharge(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "shop", migrations.FS)
	store := postgres_payment_store.New(db)
	buyer := orders.AccountID{15: 1}
	earlier := start.Add(-time.Hour)
	end := start.AddDate(0, 1, 0)
	month := payments.TestOrder(buyer, plans.Month, earlier)
	week := payments.TestOrder(orders.AccountID{15: 2}, plans.Week, earlier)
	year := payments.TestOrder(orders.AccountID{15: 3}, plans.Year, start)
	pay := func(id payments.PaymentID, order orders.Snapshot, at time.Time, source orders.Source, amount int64, currency string) payments.Payment {
		p, _, err := payments.Pay(payments.Charged{
			ID: id, Order: order, Intent: payments.IntentID("pi_" + id.String()), At: at,
			Source: source, Amount: amount, Currency: currency, LiveMode: proto.Bool(true),
		})
		require.NoError(t, err)
		require.NoError(t, store.Save(t.Context(), p))
		return p
	}
	pay("in_prior", month, earlier, "", 800, "eur")
	pay("in_renewed", month, start, "", 1000, "eur")
	reversed := pay("cs_one", week, start, "", 400, "eur")
	taken, _, _ := reversed.TakenBack(end.Add(time.Hour))
	require.NoError(t, store.Save(t.Context(), taken))
	pay("cs_usd", week, start.Add(time.Minute), "", 500, "usd")
	pay("in_first", year, start, "mail:1", 3000, "eur")
	// Equal times do not establish which came first. An untagged invoice is not proof of renewal.
	unknown := pay("in_another", year, start, "", 6000, "eur")
	refused, _, _ := unknown.Refused(start.Add(time.Hour))
	require.NoError(t, store.Save(t.Context(), refused))
	pay("cs_free", payments.TestOrder(orders.AccountID{15: 4}, plans.Week, start), start, "", 0, "usd")
	pay("cs_later", week, end, "", 300, "eur")
	got, err := report_query.NewPostgresQuery(db, false).Report(t.Context(), start)
	require.NoError(t, err)
	want := &shopv1.GetCommerceReportResponse{Excluded: &shopv1.ExcludedReceipts{}, Payers: 3, RepeatBuyers: 2, Currencies: []*shopv1.CommerceCurrency{
		{
			Currency: "eur", Charges: 4, Gross: 10400, OneOffs: 1, FirstInvoices: 1, RenewalsByOrder: 1, UnclassifiedInvoices: 1,
			Reversals: 1, ReversedAmount: 400, Refused: 1, Inputs: &shopv1.CommerceInputs{},
		},
		{Currency: "usd", Charges: 1, Gross: 500, OneOffs: 1, Inputs: &shopv1.CommerceInputs{}},
	}}
	assert.True(t, proto.Equal(want, got), "got %v", got)
}

func TestCosmeticsAndFlagsShareBuyersAndOnlySettledOrdersCount(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "shop", migrations.FS)
	ctx := t.Context()
	cards := postgres_payment_store.New(db)
	collection := postgres_cosmetics.New(db)
	flag := func(account byte, at time.Time) {
		t.Helper()
		order := payments.TestOrder(orders.AccountID{15: account}, plans.Month, at)
		suffix := order.Buyer.String()[34:]
		p, _, err := payments.Pay(payments.Charged{
			ID: payments.PaymentID("in_" + suffix), Order: order, Intent: payments.IntentID("pi_invoice_" + suffix),
			At: at, Amount: 1000, Currency: "eur", LiveMode: proto.Bool(true), Checkout: orders.CheckoutID(uuid.NewString()),
		})
		require.NoError(t, err)
		require.NoError(t, cards.Save(ctx, p))
	}
	cosmetic := func(account byte, at time.Time, state cosmetics.State, live *bool) payments.IntentID {
		t.Helper()
		isLive := live != nil && *live
		store := collection.InMode(isLive)
		o, err := store.Reserve(ctx, cosmetics.Order{
			LiveMode: isLive,
			ID:       cosmetics.OrderID(uuid.NewString()), Buyer: orders.AccountID{15: account}, AgreedAt: at,
			Offer: cosmetics.Offer{
				ProductID: "aurora", PriceID: "price_plate", Amount: 299, Currency: "eur",
				Items: []cosmetics.Item{{ItemID: "aurora", Slot: cosmetics.Frame}},
			},
		})
		require.NoError(t, err)
		suffix := o.Buyer.String()[34:]
		o.Session = checkouts.SessionID("cs_" + suffix)
		require.NoError(t, store.Bind(ctx, o.ID, o.Session, at))
		result := cosmetics.Result{State: state, Intent: payments.IntentID("pi_cosmetic_" + suffix)}
		if state == cosmetics.Paid {
			result.PaidAt, result.LiveMode = at, &isLive
		}
		require.NoError(t, store.Apply(ctx, o, result))
		if live == nil {
			// Only historical orders can lack a verified receipt mode.
			_, err = db.On(ctx).ExecContext(ctx, "UPDATE cosmetic_orders SET livemode=NULL WHERE id=$1", o.ID)
			require.NoError(t, err)
		}
		return result.Intent
	}
	flag(1, start.Add(-time.Hour))
	cosmetic(1, start, cosmetics.Paid, proto.Bool(true))
	cosmetic(2, start.Add(-time.Minute), cosmetics.Paid, proto.Bool(true))
	flag(2, start)
	refunded := cosmetic(3, start.Add(time.Hour), cosmetics.Paid, proto.Bool(true))
	require.NoError(t, collection.InMode(true).Reverse(ctx, refunded, start.AddDate(0, 1, 0)))
	cosmetic(4, start, cosmetics.Failed, proto.Bool(true))
	cosmetic(5, start, cosmetics.Processing, proto.Bool(true))
	cosmetic(6, start.AddDate(0, 1, 0), cosmetics.Paid, proto.Bool(true))
	test := cosmetic(7, start, cosmetics.Paid, proto.Bool(false))
	require.NoError(t, collection.Reverse(ctx, test, start.Add(time.Hour)))
	cosmetic(8, start, cosmetics.Paid, nil)
	got, err := report_query.NewPostgresQuery(db, false).Report(ctx, start)
	require.NoError(t, err)
	want := &shopv1.GetCommerceReportResponse{Excluded: &shopv1.ExcludedReceipts{Test: 1, Unknown: 1}, Payers: 3, RepeatBuyers: 2, Currencies: []*shopv1.CommerceCurrency{{
		Currency: "eur", Charges: 3, Gross: 1598, OneOffs: 2, FirstInvoices: 1, CosmeticOrders: 2,
		CosmeticGross: 598, Reversals: 1, ReversedAmount: 299, Inputs: &shopv1.CommerceInputs{},
	}}}
	assert.True(t, proto.Equal(want, got), "got %v", got)
}

func TestRecurringCostsAreSuggestionsUntilConfirmedAndSettlementNeverCarriesForward(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "shop", migrations.FS)
	save := save_inputs_usecase.New(postgres_inputs.New(db), cptime.NewFixedClock(start.AddDate(0, 2, 0)))
	report := report_query.NewPostgresQuery(db, false)
	in := save_inputs_usecase.In{
		Operator: cpsession.AccountID{15: 1}, Month: "2026-11", Currency: "eur", Complete: true, Net: proto.Int64(0),
		Costs: []save_inputs_usecase.Cost{{Name: "Host", Amount: 5000}, {Name: "Email, DNS", Amount: 100}},
	}
	require.NoError(t, save.Execute(t.Context(), in))
	require.ErrorIs(t, save.Execute(t.Context(), in), save_inputs_usecase.ErrChanged)
	previous, err := report.Report(t.Context(), start.AddDate(0, -1, 0))
	require.NoError(t, err)
	assert.Empty(t, previous.GetCurrencies())

	read := func(month time.Time) *shopv1.CommerceCurrency {
		row, err := report.Report(t.Context(), month)
		require.NoError(t, err)
		require.Len(t, row.GetCurrencies(), 1)
		return row.GetCurrencies()[0]
	}
	nov := read(start)
	assert.Zero(t, nov.GetCharges())
	assert.Empty(t, nov.GetCostsFrom())
	assert.True(t, nov.GetInputs().GetCostsComplete())
	assert.Equal(t, proto.Int64(0), nov.GetInputs().NetSettlement)
	assert.Equal(t, uint32(1), nov.GetInputs().GetRevision())
	dec := read(start.AddDate(0, 1, 0))
	assert.Equal(t, "2026-11", dec.GetCostsFrom())
	require.Len(t, dec.GetInputs().GetCosts(), 2)
	assert.Equal(t, "Email, DNS", dec.GetInputs().GetCosts()[1].GetName())
	assert.Equal(t, int64(100), dec.GetInputs().GetCosts()[1].GetAmount())
	assert.Nil(t, dec.GetInputs().NetSettlement)
	assert.False(t, dec.GetInputs().GetCostsComplete())
	assert.Zero(t, dec.GetInputs().GetRevision())

	in.Month, in.Net, in.Complete = "2026-12", proto.Int64(-200), false
	require.NoError(t, save.Execute(t.Context(), in))
	in.Month, in.Net, in.Revision = "2026-11", nil, 1
	require.NoError(t, save.Execute(t.Context(), in))
	require.ErrorIs(t, save.Execute(t.Context(), in), save_inputs_usecase.ErrChanged)
	updated := read(start)
	assert.Nil(t, updated.GetInputs().NetSettlement)
	assert.Equal(t, uint32(2), updated.GetInputs().GetRevision())
	assert.Equal(t, proto.Int64(-200), read(start.AddDate(0, 1, 0)).GetInputs().NetSettlement)
}
