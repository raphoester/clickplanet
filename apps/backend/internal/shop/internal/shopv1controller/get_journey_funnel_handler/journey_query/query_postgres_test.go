package journey_query_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/postgres_checkout_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics/postgres_cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys/postgres_journey_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_journey_funnel_handler/journey_query"
)

func TestJourneys(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "shop", migrations.FS)
	ctx := t.Context()
	start := time.Date(2026, 12, 1, 23, 59, 0, 0, time.UTC)
	clock := cptime.NewFixedClock(start)
	reports := postgres_journey_store.New(db, clock, slog.Default())
	query := journey_query.NewPostgresQuery(db, clock, false)
	read := func(f *shopv1.GetJourneyFunnelRequest) *shopv1.GetJourneyFunnelResponse {
		t.Helper()
		got, err := query.Funnel(ctx, f)
		require.NoError(t, err)
		return got
	}
	all := &shopv1.GetJourneyFunnelRequest{Days: 7}
	empty := read(all)
	assert.Nil(t, empty.GetFirstReport())
	assert.Empty(t, empty.GetSteps())
	assert.NotNil(t, empty.GetSales().Created)
	assert.Zero(t, empty.GetSales().GetCreated())

	guest, buyer, other := uuid.New(), uuid.New(), uuid.New()
	tab := uuid.NewString()
	record := func(account uuid.UUID, event, journey string) {
		t.Helper()
		r := &shopv1.RecordJourneyRequest{Event: event, EventId: uuid.NewString(), JourneyId: journey, Device: "iphone", Source: "mail"}
		if event != "eligible" {
			r.Product = "flag.week"
			r.Entry = "profile"
			r.Experiment = "control"
			r.Promo = proto.Bool(true)
		}
		for range 2 {
			require.NoError(t, reports.Record(ctx, account, account != guest, start, r))
		}
	}
	record(guest, "eligible", tab)
	record(guest, "eligible", uuid.NewString())
	record(guest, "auth_required", tab)
	record(guest, "auth_required", tab)
	record(guest, "auth_required", uuid.NewString())
	clock.Advance(2 * time.Minute)
	record(guest, "eligible", tab)
	record(buyer, "auth_return", tab)
	record(buyer, "eligible", tab)
	record(buyer, "checkout", tab)
	clock.Advance(31 * time.Minute)
	record(guest, "auth_required", uuid.NewString())
	clock.Advance(time.Minute)
	filtered := read(&shopv1.GetJourneyFunnelRequest{Days: 7, Product: "flag", Device: "iphone", Entry: "profile", AccountType: "guest", Tenure: "day_one", Source: "mail", Experiment: "control", Promo: proto.Bool(true)})
	assert.Nil(t, filtered.GetSales())
	require.Len(t, filtered.GetSteps(), 1)
	assert.Equal(t, "auth_required", filtered.GetSteps()[0].GetEvent())
	assert.Equal(t, uint32(4), filtered.GetSteps()[0].GetInteractions())
	assert.Equal(t, uint32(1), filtered.GetSteps()[0].GetAccounts())
	assert.Equal(t, uint32(3), filtered.GetPrompted())
	assert.Equal(t, uint32(1), filtered.GetReturned())
	assert.Equal(t, uint32(1), filtered.GetPending())

	// Even several reports of a redirect cannot create a sale.
	assert.Zero(t, read(all).GetSales().GetPayments())
	const mail orders.Source = "mail:e1856fcf-a624-4763-b17c-ee36620bafc7"
	target, err := orders.ParseTarget("", "pl")
	require.NoError(t, err)
	opened := postgres_checkout_store.New(db)
	order, err := orders.Place(orders.AccountID(buyer), plans.Week, target, true, mail, start)
	require.NoError(t, err)
	require.NoError(t, opened.Save(ctx, checkouts.Opened(checkouts.Page{Session: "cs_1"}, order)))
	paid := postgres_payment_store.New(db)
	pay := func(id string, account uuid.UUID, at time.Time, currency string, source orders.Source, mode *bool) payments.Payment {
		t.Helper()
		charge := payments.Charged{
			ID: payments.PaymentID("cs_" + id), Intent: payments.IntentID("pi_" + id),
			Order: payments.TestOrder(orders.AccountID(account), plans.Week, at), Amount: 400, Currency: currency, At: at, Source: source, LiveMode: mode,
		}
		if id == "1" {
			charge.Checkout, charge.Order = order.Checkout(), order.TakeSnapshot()
		}
		payment, _, err := payments.Pay(charge)
		require.NoError(t, err)
		require.NoError(t, paid.Save(ctx, payment))
		return payment
	}
	refunded, _, _ := pay("1", buyer, start, "eur", mail, proto.Bool(true)).TakenBack(clock.Now())
	require.NoError(t, paid.Save(ctx, refunded))
	pay("2", buyer, start, "eur", "", proto.Bool(true))
	pay("3", other, start, "usd", "", proto.Bool(true))
	pay("4", buyer, start.AddDate(0, 0, -7), "eur", "", proto.Bool(true))
	pay("test", guest, start, "usd", mail, proto.Bool(false))
	pay("legacy", buyer, start, "usd", "", nil)
	got := read(all)
	require.Len(t, got.GetSteps(), 4)
	eligible := got.GetSteps()[3]
	assert.Equal(t, "eligible", eligible.GetEvent())
	assert.Equal(t, uint32(2), eligible.GetAccounts())
	assert.Equal(t, uint32(3), eligible.GetInteractions())
	assert.Equal(t, start, got.GetFirstReport().AsTime())
	sales := got.GetSales()
	assert.Equal(t, uint32(1), sales.GetCreated())
	assert.Equal(t, uint32(3), sales.GetPayments())
	assert.EqualValues(t, 1, sales.GetExcluded().GetTest())
	assert.EqualValues(t, 1, sales.GetExcluded().GetUnknown())
	assert.Equal(t, uint32(2), sales.GetPayers())
	assert.Equal(t, uint32(1), sales.GetRepeatPayers())
	assert.Equal(t, uint32(1), sales.GetTakenBack())
	assert.Equal(t, uint32(2), sales.GetActive().GetAccounts())
	assert.Equal(t, uint32(1), sales.GetActive().GetPayers())
	assert.Equal(t, int64(800), sales.GetActive().GetGrossEurCents())
	tagged := read(&shopv1.GetJourneyFunnelRequest{Days: 7, Product: "flag.week", Source: "mail"})
	assert.Equal(t, uint32(1), tagged.GetSales().GetCreated())
	assert.Equal(t, uint32(1), tagged.GetSales().GetOutcomes().GetReversed())
	assert.Nil(t, tagged.GetSales().GetActive())
	assert.Equal(t, uint32(1), tagged.GetSales().GetPayments())
	assert.EqualValues(t, 1, tagged.GetSales().GetExcluded().GetTest())
	assert.Zero(t, tagged.GetSales().GetExcluded().GetUnknown())
	assert.Zero(t, read(&shopv1.GetJourneyFunnelRequest{Days: 7, Product: "nameplate.aurora"}).GetSales().GetPayments())
	assert.Zero(t, read(&shopv1.GetJourneyFunnelRequest{Days: 1}).GetSales().GetPayments())
	pay("5", buyer, start, "usd", "", proto.Bool(true))
	assert.Nil(t, read(all).GetSales().GetActive().GrossEurCents)

	// The full account cannot spend the shared quota. A new account still can.
	_, err = db.On(ctx).ExecContext(ctx, "UPDATE journey_budgets SET reports = 200 WHERE account_hash = sha256(uuid_send($1::uuid))", guest)
	require.NoError(t, err)
	err = reports.Record(ctx, guest, false, start, &shopv1.RecordJourneyRequest{Event: "visit", EventId: uuid.NewString(), JourneyId: tab})
	require.ErrorIs(t, err, journeys.ErrFull)
	assert.Len(t, read(all).GetSteps(), 4)
	record(other, "visit", uuid.NewString())
	_, err = db.On(ctx).ExecContext(ctx, "UPDATE journey_budgets SET reports = 50000 WHERE account_hash = ''::bytea")
	require.NoError(t, err)
	assert.True(t, read(all).GetCapped())
	err = reports.Record(ctx, buyer, true, start, &shopv1.RecordJourneyRequest{Event: "visit", EventId: uuid.NewString(), JourneyId: tab})
	require.ErrorIs(t, err, journeys.ErrFull)
	clock.Advance(14 * 24 * time.Hour)
	require.NoError(t, reports.Prune(ctx))
	var remaining int
	require.NoError(t, db.On(ctx).QueryRowContext(ctx, "SELECT (SELECT count(*) FROM journey_events) + (SELECT count(*) FROM journey_budgets)").Scan(&remaining))
	assert.Zero(t, remaining)
}

func TestCheckoutOutcomesAreIndependentOfChargeDateAndBrowserReports(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "shop", migrations.FS)
	ctx := t.Context()
	at := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	now := at.Add(time.Hour)
	clock := cptime.NewFixedClock(now)
	query := journey_query.NewPostgresQuery(db, clock, false)
	read := func(product string) *shopv1.JourneySales {
		t.Helper()
		got, err := query.Funnel(ctx, &shopv1.GetJourneyFunnelRequest{Days: 1, Product: product})
		require.NoError(t, err)
		require.NotNil(t, got.GetSales())
		return got.GetSales()
	}

	opened := postgres_checkout_store.New(db)
	buyer := orders.AccountID(uuid.New())
	target, err := orders.ParseTarget("", "pl")
	require.NoError(t, err)
	page := func(session checkouts.SessionID) orders.Order {
		t.Helper()
		order, err := orders.Place(buyer, plans.Month, target, true, "", at)
		require.NoError(t, err)
		attempt := checkouts.Reserved(order, plans.Offer{Price: plans.Price{ID: "price_month"}})
		require.NoError(t, opened.Reserve(ctx, attempt))
		if session != "" {
			require.NoError(t, opened.Bind(ctx, order.Checkout(), session))
		}
		return order
	}
	page("")
	page("cs_pending")
	_, err = db.On(ctx).ExecContext(ctx, `INSERT INTO checkouts(session_id,target_kind,target,opened_at)
		VALUES ('cs_legacy','flag','pl',$1)`, at)
	require.NoError(t, err)
	for _, outcome := range []string{"expired", "failed", "paid"} {
		id := "cs_" + outcome
		order := page(checkouts.SessionID(id))
		status := outcome
		if outcome == "paid" {
			charge, _, err := payments.Pay(payments.Charged{
				ID: "in_month", Checkout: order.Checkout(), Order: order.TakeSnapshot(), Intent: "pi_month", At: at,
				Amount: 1000, Currency: "eur", LiveMode: proto.Bool(true),
			})
			require.NoError(t, err)
			require.NoError(t, postgres_payment_store.New(db).Save(ctx, charge))
			status = "failed" // A late failure cannot undo the initial invoice.
		}
		_, err := db.On(ctx).ExecContext(ctx, `INSERT INTO stripe_events(id,received_at,checkout_id,session_id,outcome)
			VALUES ($1,$2,$3,$4,$5)`, "evt_"+outcome, at, order.Checkout(), id, status)
		require.NoError(t, err)
	}
	flags := read("flag")
	assert.Equal(t, uint32(5), flags.GetCreated())
	assert.Equal(t, uint32(1), flags.GetPayments())
	want := &shopv1.JourneyCheckouts{KnownBuyers: 1, Pending: 1, Paid: 1, Expired: 1, Failed: 1, Unknown: 1}
	assert.True(t, proto.Equal(want, flags.GetOutcomes()), "got %v", flags.GetOutcomes())
	assert.Equal(t, uint32(4), read("flag.month").GetCreated(), "historical pages have no plan")
	assert.Zero(t, read("flag.week").GetCreated())

	collection := postgres_cosmetics.New(db).InMode(true)
	o, err := collection.Reserve(ctx, cosmetics.Order{
		LiveMode: true,
		ID:       cosmetics.OrderID(uuid.NewString()), Buyer: buyer, AgreedAt: at,
		Offer: cosmetics.Offer{
			ProductID: "nameplate.aurora", PriceID: "price_plate", Amount: 299, Currency: "eur",
			Items: []cosmetics.Item{{ItemID: "aurora", Slot: cosmetics.Frame}},
		},
	})
	require.NoError(t, err)
	o.Session = "cs_cosmetic"
	require.NoError(t, collection.Bind(ctx, o.ID, o.Session, at))
	assert.Equal(t, uint32(1), read("nameplate.aurora").GetOutcomes().GetPending())
	require.NoError(t, collection.Apply(ctx, o, cosmetics.Result{
		State: cosmetics.Paid, Intent: "pi_cosmetic", PaidAt: at, LiveMode: proto.Bool(true),
	}))
	require.NoError(t, collection.Reverse(ctx, "pi_cosmetic", now))
	plates := read("nameplate.aurora")
	assert.Equal(t, uint32(1), plates.GetCosmeticPayments())
	assert.Equal(t, uint32(1), plates.GetTakenBack())
	assert.Equal(t, uint32(1), plates.GetOutcomes().GetReversed())
	all := read("")
	assert.Equal(t, uint32(1), all.GetPayers())
	assert.Equal(t, uint32(1), all.GetRepeatPayers())
	assert.Equal(t, uint32(2), all.GetPayments())
	assert.Equal(t, uint32(6), all.GetCreated())
	assert.Zero(t, all.GetActive().GetAccounts(), "a purchase cannot create a browser event")

	// Historical and simulated page outcomes must never look like live reversals or payers.
	_, err = db.On(ctx).ExecContext(ctx, "UPDATE cosmetic_orders SET livemode = false")
	require.NoError(t, err)
	_, err = db.On(ctx).ExecContext(ctx, "UPDATE payments SET livemode = NULL")
	require.NoError(t, err)
	all = read("")
	assert.EqualValues(t, 1, all.GetExcluded().GetTest())
	assert.EqualValues(t, 1, all.GetExcluded().GetUnknown())
	assert.Zero(t, all.GetPayments())
	assert.Zero(t, all.GetPayers())
	assert.Zero(t, all.GetRepeatPayers())
	assert.Zero(t, all.GetTakenBack())
	assert.Zero(t, all.GetOutcomes().GetPaid())
	assert.Zero(t, all.GetOutcomes().GetReversed())
	assert.EqualValues(t, 3, all.GetOutcomes().GetUnknown())
	assert.EqualValues(t, 1, read("nameplate.aurora").GetExcluded().GetTest())
	assert.Zero(t, read("flag").GetExcluded().GetTest())
}
