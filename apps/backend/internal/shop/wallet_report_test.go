package shop_test

import (
	"log/slog"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys/postgres_journey_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_commerce_report_handler/report_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_journey_funnel_handler/journey_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/record_journey_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet/postgres_wallet"
)

func TestWalletReportsSeparateTestFundingFromGamePurchasesAndLiveRevenue(t *testing.T) {
	ctx := t.Context()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	store := postgres_wallet.New(db)
	buyer := orders.AccountID(uuid.New())
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	clock := cptime.NewFixedClock(start)
	record := record_journey_handler.New(postgres_journey_store.New(db, clock, slog.Default()), true)
	for product, event := range map[string]string{"": "eligible", "shekels": "checkout", "freeze": "intent"} {
		_, err := record.RecordJourney(cpctx.AddLinkedToContext(cpctx.AddAccountToContext(ctx, buyer.String())),
			connect.NewRequest(&shopv1.RecordJourneyRequest{
				EventId: uuid.NewString(), JourneyId: uuid.NewString(),
				Event: event, Product: product, Device: "desktop", Source: "unknown",
			}))
		require.NoError(t, err)
	}
	topUp := func(quantity uint32, state wallet.State) payments.IntentID {
		t.Helper()
		quote, err := wallet.Price(quantity)
		require.NoError(t, err)
		o := wallet.TopUp{ID: wallet.ID(uuid.NewString()), RequestID: uuid.NewString(), Buyer: buyer, Quote: quote, AgreedAt: start}
		if quantity == 15 { // An exact shortfall agreed yesterday, paid today.
			o.SKU, o.Source, o.AgreedAt = "freeze", "mail:e1856fcf-a624-4763-b17c-ee36620bafc7", start.Add(-time.Minute)
		}
		o, err = store.Reserve(ctx, o, wallet.Offer{SKU: "freeze", Cost: 5})
		require.NoError(t, err)
		if state == wallet.Pending {
			return "" // A reservation with no hosted session.
		}
		o.Session = checkouts.SessionID("cs_" + string(o.ID))
		require.NoError(t, store.Bind(ctx, o, o.AgreedAt))
		result := wallet.Result{State: state, Intent: payments.IntentID("pi_" + string(o.ID))}
		if state == wallet.Paid {
			result.PaidAt, result.LiveMode = start, proto.Bool(false)
		}
		require.NoError(t, store.Apply(ctx, o, result))
		return result.Intent
	}
	shortfall := topUp(15, wallet.Paid)
	topUp(250, wallet.Paid)
	pack := topUp(50, wallet.Paid)
	topUp(50, wallet.Expired)
	topUp(50, wallet.Failed)
	topUp(50, wallet.Processing)
	topUp(500, wallet.Pending)
	for _, r := range []wallet.Reversal{{Intent: shortfall, Cents: 20}, {Intent: shortfall, Cents: 40}, {Intent: pack, Cents: 200}} {
		r.At = start.Add(time.Minute)
		matched, err := store.Reverse(ctx, r)
		require.NoError(t, err)
		require.True(t, matched)
	}
	flag, err := orders.ParseTarget("", "pl")
	require.NoError(t, err)
	for _, state := range []wallet.State{wallet.Delivered, wallet.Delivered, wallet.Processing, wallet.Refunded} {
		r := wallet.Receipt{
			ID: wallet.ID(uuid.NewString()), RequestID: uuid.NewString(), Buyer: buyer,
			SKU: "freeze", Cost: 5, AgreedAt: start.Add(2 * time.Minute), State: wallet.Processing,
		}
		if state == wallet.Refunded {
			r.SKU, r.Cost, r.Target = "flag.week", 100, flag
		}
		_, err := store.Debit(ctx, r, wallet.Offer{SKU: r.SKU, Cost: r.Cost}, []orders.Target{r.Target})
		require.NoError(t, err)
		if state != wallet.Processing {
			require.NoError(t, store.Finish(ctx, r.Delivery(), state, r.AgreedAt))
		}
	}

	clock.Advance(time.Hour)
	query := journey_query.NewPostgresQuery(db, clock, true)
	read := func(product, source, device string) *shopv1.GetJourneyFunnelResponse {
		t.Helper()
		got, err := query.Funnel(ctx, &shopv1.GetJourneyFunnelRequest{Days: 1, Product: product, Source: source, Device: device})
		require.NoError(t, err)
		return got
	}
	want := &shopv1.TestWalletReport{
		Funding: &shopv1.TestWalletFunding{
			Checkouts: 5, Pending: 1, Failed: 1, Expired: 1, TopUps: 3, Funders: 1,
			GrossEurCents: 1210, ReversedEurCents: 240, CreditedShekels: 315, RevokedShekels: 60,
		},
		Products: []*shopv1.TestWalletProduct{
			{Product: "flag.week", Refunded: 1, ReturnedShekels: 100},
			{Product: "freeze", Buyers: 1, Delivered: 2, Processing: 1, SpentShekels: 10},
		},
	}
	month, err := report_query.NewPostgresQuery(db, true).Report(ctx, start)
	require.NoError(t, err)
	assert.True(t, proto.Equal(&shopv1.GetCommerceReportResponse{Excluded: &shopv1.ExcludedReceipts{}, TestWallet: want}, month), "got %v", month)
	all := read("", "", "")
	assert.True(t, proto.Equal(want, all.GetTestWallet()), "got %v", all)
	assert.Zero(t, all.GetSales().GetCreated())
	assert.Zero(t, all.GetSales().GetPayments())
	assert.EqualValues(t, 1, all.GetSales().GetActive().GetAccounts())
	assert.Zero(t, all.GetSales().GetActive().GetPayers())
	assert.Zero(t, all.GetSales().GetActive().GetGrossEurCents())
	mail := read("shekels", "mail", "").GetTestWallet()
	assert.Empty(t, mail.GetProducts())
	assert.Zero(t, mail.GetFunding().GetCheckouts())
	assert.EqualValues(t, 1, mail.GetFunding().GetTopUps())
	assert.EqualValues(t, 60, mail.GetFunding().GetGrossEurCents())
	assert.Empty(t, read("", "unknown", "").GetTestWallet().GetProducts())
	assert.True(t, proto.Equal(&shopv1.TestWalletReport{Products: want.Products[:1]}, read("flag", "", "").GetTestWallet()))
	assert.True(t, proto.Equal(&shopv1.TestWalletReport{Products: want.Products[1:]}, read("freeze", "", "").GetTestWallet()))
	browser := read("shekels", "", "desktop")
	assert.Nil(t, browser.GetTestWallet())
	require.Len(t, browser.GetSteps(), 1)
	assert.Equal(t, "checkout", browser.GetSteps()[0].GetEvent())
}
