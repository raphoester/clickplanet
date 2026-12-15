package shop_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys/postgres_journey_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_commerce_report_handler/report_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_journey_funnel_handler/journey_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_source_funnel_handler/funnel_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/record_journey_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet/postgres_wallet"
)

const fundingMail orders.Source = "mail:e1856fcf-a624-4763-b17c-ee36620bafc7"

// Give the real store a deterministic database clock across UTC boundaries.
// Only this fixture's reversal inserts use it. Existing entries stay immutable.
func reversalClock(t *testing.T, db cppg.Conn) func(time.Time) {
	t.Helper()
	ctx := t.Context()
	_, err := db.On(ctx).ExecContext(ctx, `
		CREATE TABLE test_clock (posted_at timestamptz);
		INSERT INTO test_clock DEFAULT VALUES;
		CREATE FUNCTION test_posting_time() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			NEW.recorded_at := (SELECT posted_at FROM test_clock);
			RETURN NEW;
		END $$;
		CREATE TRIGGER test_posting_time BEFORE INSERT ON wallet_entries
			FOR EACH ROW WHEN (NEW.reason='reversal') EXECUTE FUNCTION test_posting_time()`)
	require.NoError(t, err)
	return func(at time.Time) {
		t.Helper()
		_, err := db.On(ctx).ExecContext(ctx, "UPDATE test_clock SET posted_at=$1", at)
		require.NoError(t, err)
	}
}

func TestWalletReportsBeforeFirstOrder(t *testing.T) {
	ctx := t.Context()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	clock := cptime.NewFixedClock(start.Add(time.Hour))
	empty := &shopv1.WalletReport{Funding: &shopv1.WalletFunding{}}
	for _, live := range []bool{false, true} {
		store := postgres_wallet.New(db).InMode(live)
		require.NoError(t, store.CheckMode(ctx, live))
		month, err := report_query.NewPostgresQuery(db, &live).Report(ctx, start)
		require.NoError(t, err)
		query := journey_query.NewPostgresQuery(db, clock, &live)
		read := func(product, device string) *shopv1.GetJourneyFunnelResponse {
			t.Helper()
			got, err := query.Funnel(ctx, &shopv1.GetJourneyFunnelRequest{Days: 1, Product: product, Device: device})
			require.NoError(t, err)
			return got
		}
		funding, purchases := read("shekels", ""), read("freeze", "")
		if live {
			assert.True(t, proto.Equal(empty, month.GetLiveWallet()))
			assert.True(t, proto.Equal(empty, funding.GetLiveWallet()))
			assert.True(t, proto.Equal(&shopv1.WalletReport{}, purchases.GetLiveWallet()))
			assert.Nil(t, month.GetTestWallet())
			assert.Nil(t, funding.GetTestWallet())
		} else {
			assert.True(t, proto.Equal(empty, month.GetTestWallet()))
			assert.True(t, proto.Equal(empty, funding.GetTestWallet()))
			assert.True(t, proto.Equal(&shopv1.WalletReport{}, purchases.GetTestWallet()))
			assert.Nil(t, month.GetLiveWallet())
			assert.Nil(t, funding.GetLiveWallet())
		}
		browser := read("shekels", "desktop")
		assert.Nil(t, browser.GetLiveWallet())
		assert.Nil(t, browser.GetTestWallet())
	}
}

func TestWalletReportsSeparateFundingFromGamePurchases(t *testing.T) {
	t.Run("sandbox", func(t *testing.T) { checkWalletReports(t, false) })
	t.Run("live", func(t *testing.T) { checkWalletReports(t, true) })
}

func checkWalletReports(t *testing.T, live bool) {
	t.Helper()
	ctx := t.Context()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	store := postgres_wallet.New(db).InMode(live)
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
		if live {
			o.LiveMode, o.TaxCode = true, "txcd_12345678"
		}
		if state == wallet.Pending || state == wallet.Expired {
			o.Source = "mail:other" // Only the expired order had a hosted page.
		}
		if quantity == 15 { // An exact shortfall agreed yesterday, paid today.
			o.SKU, o.Source, o.AgreedAt = "freeze", fundingMail, start.Add(-time.Minute)
		}
		o, err = store.Reserve(ctx, o, wallet.Offer{SKU: "freeze", Cost: 5}, wallet.Tariff{})
		require.NoError(t, err)
		if state == wallet.Pending {
			return "" // A reservation with no hosted session.
		}
		o.Session = checkouts.SessionID("cs_" + string(o.ID))
		require.NoError(t, store.Bind(ctx, o, o.AgreedAt))
		result := wallet.Result{State: state, Intent: payments.IntentID("pi_" + string(o.ID))}
		if state == wallet.Paid {
			result.PaidAt, result.LiveMode = start, proto.Bool(live)
		}
		require.NoError(t, store.Apply(ctx, o, result))
		return result.Intent
	}
	shortfall := topUp(15, wallet.Paid)
	topUp(350, wallet.Paid)
	pack := topUp(50, wallet.Paid)
	topUp(50, wallet.Expired)
	topUp(50, wallet.Failed)
	topUp(50, wallet.Processing)
	topUp(125, wallet.Pending)
	setPostingTime := reversalClock(t, db)
	setPostingTime(start.Add(time.Minute))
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
			LiveMode: live, SKU: "freeze", Cost: 5, AgreedAt: start.Add(2 * time.Minute), State: wallet.Processing,
		}
		if state == wallet.Refunded {
			r.SKU, r.Cost, r.Target = "flag.week", 125, flag
		}
		_, err := store.Debit(ctx, r, wallet.Offer{SKU: r.SKU, Cost: r.Cost}, []orders.Target{r.Target})
		require.NoError(t, err)
		if state != wallet.Processing {
			require.NoError(t, store.Finish(ctx, r.Delivery(), state, r.AgreedAt))
		}
	}

	clock.Advance(time.Hour)
	query := journey_query.NewPostgresQuery(db, clock, &live)
	read := func(product, source, device string) *shopv1.GetJourneyFunnelResponse {
		t.Helper()
		got, err := query.Funnel(ctx, &shopv1.GetJourneyFunnelRequest{Days: 1, Product: product, Source: source, Device: device})
		require.NoError(t, err)
		return got
	}
	want := &shopv1.WalletReport{
		Funding: &shopv1.WalletFunding{
			Checkouts: 5, Pending: 1, Failed: 1, Expired: 1, TopUps: 3, Funders: 1,
			GrossEurCents: 1240, ReversedEurCents: 240, CreditedShekels: 415, RevokedShekels: 60,
		},
		Products: []*shopv1.WalletProduct{
			{Product: "flag.week", Refunded: 1, ReturnedShekels: 125},
			{Product: "freeze", Buyers: 1, Delivered: 2, Processing: 1, SpentShekels: 10},
		},
	}
	month, err := report_query.NewPostgresQuery(db, &live).Report(ctx, start)
	require.NoError(t, err)
	all := read("", "", "")
	tagged := read("shekels", "mail", "")
	bySource, err := funnel_query.NewPostgresQuery(db, &live).Funnel(ctx, []orders.Source{fundingMail, "mail:other"})
	require.NoError(t, err)
	require.Len(t, bySource.GetFunnels(), 2)
	source, other := bySource.GetFunnels()[0], bySource.GetFunnels()[1]
	assert.Zero(t, other.GetPaid())
	assert.Zero(t, all.GetSales().GetCreated())
	assert.EqualValues(t, 1, all.GetSales().GetActive().GetAccounts())
	assert.Zero(t, all.GetSales().GetExcluded().GetTest())
	assert.Zero(t, read("freeze", "", "").GetSales().GetPayments())
	panel := (*shopv1.GetJourneyFunnelResponse).GetTestWallet
	expected := &shopv1.GetCommerceReportResponse{Excluded: &shopv1.ExcludedReceipts{}}
	if live {
		panel = (*shopv1.GetJourneyFunnelResponse).GetLiveWallet
		expected.LiveWallet, expected.Payers = want, 1
		// All three payments tied. Only the recent window counts that as a repeat.
		expected.Currencies = []*shopv1.CommerceCurrency{{
			Currency: "eur", Gross: 1240, Charges: 3, OneOffs: 3, Inputs: &shopv1.CommerceInputs{},
		}}
		assert.Nil(t, all.GetTestWallet())
		assert.EqualValues(t, 3, all.GetSales().GetPayments())
		assert.EqualValues(t, 1, all.GetSales().GetPayers())
		assert.EqualValues(t, 1, all.GetSales().GetRepeatPayers())
		assert.EqualValues(t, 1, all.GetSales().GetActive().GetPayers())
		assert.EqualValues(t, 1240, all.GetSales().GetActive().GetGrossEurCents())
		assert.EqualValues(t, 1, tagged.GetSales().GetPayments())
		assert.EqualValues(t, 2, read("", "unknown", "").GetSales().GetPayments())
		assert.EqualValues(t, 1, source.GetOpened())
		assert.EqualValues(t, 1, other.GetOpened())
		assert.EqualValues(t, 1, source.GetPaid())
	} else {
		expected.TestWallet = want
		assert.Nil(t, all.GetLiveWallet())
		assert.Zero(t, all.GetSales().GetPayments())
		assert.Zero(t, all.GetSales().GetActive().GetPayers())
		assert.Zero(t, all.GetSales().GetActive().GetGrossEurCents())
		assert.Zero(t, source.GetOpened())
		assert.Zero(t, other.GetOpened())
		assert.Zero(t, source.GetPaid())
	}
	assert.True(t, proto.Equal(expected, month), "got %v", month)
	assert.True(t, proto.Equal(want, panel(all)), "got %v", all)
	mail := panel(tagged)
	assert.Empty(t, mail.GetProducts())
	assert.Zero(t, mail.GetFunding().GetCheckouts())
	assert.EqualValues(t, 1, mail.GetFunding().GetTopUps())
	assert.EqualValues(t, 60, mail.GetFunding().GetGrossEurCents())
	assert.Empty(t, panel(read("", "unknown", "")).GetProducts())
	assert.True(t, proto.Equal(&shopv1.WalletReport{Products: want.Products[:1]}, panel(read("flag", "", ""))))
	assert.True(t, proto.Equal(&shopv1.WalletReport{Products: want.Products[1:]}, panel(read("freeze", "", ""))))
	browser := read("shekels", "", "desktop")
	assert.Nil(t, browser.GetTestWallet())
	assert.Nil(t, browser.GetLiveWallet())
	require.Len(t, browser.GetSteps(), 1)
	assert.Equal(t, "checkout", browser.GetSteps()[0].GetEvent())
}

func fundReportWallet(t *testing.T, store postgres_wallet.Store, order wallet.TopUp) payments.IntentID {
	t.Helper()
	ctx := t.Context()
	quote, err := wallet.Price(50)
	require.NoError(t, err)
	order.ID, order.RequestID, order.Quote = wallet.ID(uuid.NewString()), uuid.NewString(), quote
	if order.LiveMode {
		order.TaxCode = "txcd_12345678"
	}
	o, err := store.Reserve(ctx, order, wallet.Offer{}, wallet.Tariff{})
	require.NoError(t, err)
	o.Session = checkouts.SessionID("cs_" + string(o.ID))
	require.NoError(t, store.Bind(ctx, o, o.AgreedAt))
	result := wallet.Result{
		State: wallet.Paid, Intent: payments.IntentID("pi_" + string(o.ID)), PaidAt: o.AgreedAt, LiveMode: proto.Bool(o.LiveMode),
	}
	for range 2 {
		require.NoError(t, store.Apply(ctx, o, result))
	}
	return result.Intent
}

func TestWalletReportsForFailedRefundAndReplacement(t *testing.T) {
	t.Run("live", func(t *testing.T) { checkRefundReports(t, true) })
	t.Run("sandbox", func(t *testing.T) { checkRefundReports(t, false) })
}

func checkRefundReports(t *testing.T, live bool) {
	t.Helper()
	ctx := t.Context()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	store := postgres_wallet.New(db).InMode(live)
	dec := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	paid, jan := dec.Add(-time.Hour), dec.AddDate(0, 1, 0)
	intent := fundReportWallet(t, store, wallet.TopUp{
		Buyer: orders.AccountID(uuid.New()), AgreedAt: paid, Source: fundingMail, LiveMode: live,
	})
	setPostingTime := reversalClock(t, db)
	post := func(at time.Time, refund wallet.Refund) {
		t.Helper()
		setPostingTime(at)
		matched, err := store.Reverse(ctx, wallet.Reversal{Intent: intent, At: paid, Refunds: []wallet.Refund{refund}})
		require.NoError(t, err)
		require.True(t, matched)
	}
	monthly := report_query.NewPostgresQuery(db, &live)
	funnel := func(at time.Time, days uint32) *shopv1.GetJourneyFunnelResponse {
		t.Helper()
		query := journey_query.NewPostgresQuery(db, cptime.NewFixedClock(at.Add(30*time.Minute)), &live)
		got, err := query.Funnel(ctx, &shopv1.GetJourneyFunnelRequest{Days: days, Product: "shekels", Source: "mail"})
		require.NoError(t, err)
		return got
	}
	check := func(at time.Time, want *shopv1.WalletFunding) {
		t.Helper()
		start := time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, time.UTC)
		month, err := monthly.Report(ctx, start)
		require.NoError(t, err)
		recent := funnel(at, 1)
		m, r := month.GetLiveWallet(), recent.GetLiveWallet()
		if !live {
			m, r = month.GetTestWallet(), recent.GetTestWallet()
		}
		assert.True(t, proto.Equal(want, m.GetFunding()), "%s monthly: %v", start, m)
		assert.True(t, proto.Equal(want, r.GetFunding()), "%s recent: %v", at, r)
		if live && at.Equal(paid) {
			require.Len(t, month.GetCurrencies(), 1)
			assert.EqualValues(t, 200, month.GetCurrencies()[0].GetGross())
			assert.EqualValues(t, 1, month.GetCurrencies()[0].GetCharges())
			assert.EqualValues(t, 1, recent.GetSales().GetPayments())
		} else {
			assert.Empty(t, month.GetCurrencies())
			assert.Zero(t, recent.GetSales().GetPayments())
		}
	}

	post(paid.Add(time.Minute), wallet.Refund{ID: "re_a", Cents: 90})
	post(dec, wallet.Refund{ID: "re_a", Cents: 90, Failed: true})
	payment := &shopv1.WalletFunding{Checkouts: 1, TopUps: 1, Funders: 1, GrossEurCents: 200, CreditedShekels: 50}
	if live {
		// In a single window the two postings cancel, leaving the full gross once.
		both := funnel(dec, 2).GetLiveWallet().GetFunding()
		assert.True(t, proto.Equal(payment, both), "got %v", both)
	} else {
		check(paid, payment)
	}

	// A replacement can reach the same cumulative amount as the first refund.
	post(jan, wallet.Refund{ID: "re_b", Cents: 90})
	payment.ReversedEurCents, payment.RevokedShekels = 90, 22
	check(paid, payment)
	if live {
		check(dec, &shopv1.WalletFunding{ReversedEurCents: -90, RevokedShekels: -22})
		check(jan, &shopv1.WalletFunding{ReversedEurCents: 90, RevokedShekels: 22})
	} else {
		check(dec, &shopv1.WalletFunding{})
		check(jan, &shopv1.WalletFunding{})
	}
}

func TestLiveWalletReportsCountRepeatBuyersAcrossLedgersAndOnlyNewReversalsByPostingDate(t *testing.T) {
	ctx := t.Context()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	store := postgres_wallet.New(db).InMode(true)
	direct := postgres_payment_store.New(db)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	before, after := start.Add(-time.Hour), start.AddDate(0, 1, 0)
	fund := func(buyer orders.AccountID, paid time.Time, source orders.Source) payments.IntentID {
		t.Helper()
		return fundReportWallet(t, store, wallet.TopUp{Buyer: buyer, AgreedAt: paid, LiveMode: true, Source: source})
	}
	flag := func(buyer orders.AccountID, at time.Time, mode *bool) {
		t.Helper()
		id := strings.ReplaceAll(uuid.NewString(), "-", "")
		p, _, err := payments.Pay(payments.Charged{
			ID: payments.PaymentID("cs_" + id), Intent: payments.IntentID("pi_" + id), At: at, Amount: 400,
			Order: payments.TestOrder(buyer, plans.Week, at), Currency: "eur", LiveMode: mode, Source: fundingMail,
		})
		require.NoError(t, err)
		require.NoError(t, direct.Save(ctx, p))
	}
	a, b, c := orders.AccountID(uuid.New()), orders.AccountID(uuid.New()), orders.AccountID(uuid.New())
	intent := fund(a, before, fundingMail)
	flag(a, start, proto.Bool(true))
	flag(b, before, proto.Bool(true))
	fund(b, start, "")
	flag(c, before, nil)
	fund(c, start, "")
	flag(c, start.Add(time.Minute), proto.Bool(true))

	setPostingTime := reversalClock(t, db)
	for _, r := range []struct {
		cents  uint32
		posted time.Time
	}{
		{1, before}, // No whole unit yet.
		{5, start},
		{12, start.Add(time.Minute)},
		{12, start.Add(time.Minute)},
		{0, after}, // A lost dispute reverses only what remains.
	} {
		setPostingTime(r.posted)
		matched, err := store.Reverse(ctx, wallet.Reversal{Intent: intent, Cents: r.cents, At: before})
		require.NoError(t, err)
		require.True(t, matched)
	}
	monthly := report_query.NewPostgresQuery(db, new(true))
	read := func(date time.Time) *shopv1.GetCommerceReportResponse {
		t.Helper()
		report, err := monthly.Report(ctx, date)
		require.NoError(t, err)
		return report
	}
	nov := read(start.AddDate(0, -1, 0))
	assert.EqualValues(t, 1, nov.GetExcluded().GetUnknown())
	assert.EqualValues(t, 1, nov.GetLiveWallet().GetFunding().GetReversedEurCents())
	assert.Zero(t, nov.GetLiveWallet().GetFunding().GetRevokedShekels())
	dec := read(start)
	assert.EqualValues(t, 3, dec.GetPayers())
	assert.EqualValues(t, 3, dec.GetRepeatBuyers())
	require.Len(t, dec.GetCurrencies(), 1)
	eur := dec.GetCurrencies()[0]
	assert.EqualValues(t, 4, eur.GetCharges())
	assert.EqualValues(t, 1200, eur.GetGross())
	assert.Zero(t, eur.GetReversedAmount())
	assert.EqualValues(t, 11, dec.GetLiveWallet().GetFunding().GetReversedEurCents())
	assert.EqualValues(t, 3, dec.GetLiveWallet().GetFunding().GetRevokedShekels())
	jan := read(after)
	assert.Empty(t, jan.GetCurrencies())
	assert.Zero(t, jan.GetPayers())
	assert.EqualValues(t, 188, jan.GetLiveWallet().GetFunding().GetReversedEurCents())
	assert.EqualValues(t, 47, jan.GetLiveWallet().GetFunding().GetRevokedShekels())

	query := journey_query.NewPostgresQuery(db, cptime.NewFixedClock(start.Add(time.Hour)), new(true))
	recent, err := query.Funnel(ctx, &shopv1.GetJourneyFunnelRequest{Days: 1})
	require.NoError(t, err)
	assert.EqualValues(t, 3, recent.GetSales().GetPayers())
	assert.EqualValues(t, 1, recent.GetSales().GetRepeatPayers())
	assert.EqualValues(t, 4, recent.GetSales().GetPayments())
	assert.True(t, proto.Equal(dec.GetLiveWallet(), recent.GetLiveWallet()))
	mail, err := query.Funnel(ctx, &shopv1.GetJourneyFunnelRequest{Days: 1, Source: "mail", Product: "shekels"})
	require.NoError(t, err)
	assert.Zero(t, mail.GetSales().GetPayments())
	assert.Zero(t, mail.GetLiveWallet().GetFunding().GetTopUps())
	assert.EqualValues(t, 11, mail.GetLiveWallet().GetFunding().GetReversedEurCents())
	untagged, err := query.Funnel(ctx, &shopv1.GetJourneyFunnelRequest{Days: 1, Source: "unknown"})
	require.NoError(t, err)
	assert.EqualValues(t, 2, untagged.GetSales().GetPayments())
	assert.Zero(t, untagged.GetLiveWallet().GetFunding().GetReversedEurCents())
}

func TestDirectReportsBeforeWalletTables(t *testing.T) {
	ctx := t.Context()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	const beforeWallet = 20261212230406
	require.NoError(t, db.MigrateTo(ctx, migrations.FS, beforeWallet))
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	month, err := report_query.NewPostgresQuery(db, nil).Report(ctx, start)
	require.NoError(t, err)
	assert.Empty(t, month.GetCurrencies())
	assert.Nil(t, month.GetTestWallet())
	assert.Nil(t, month.GetLiveWallet())
	clock := cptime.NewFixedClock(start.Add(time.Hour))
	recent, err := journey_query.NewPostgresQuery(db, clock, nil).Funnel(ctx, &shopv1.GetJourneyFunnelRequest{Days: 1})
	require.NoError(t, err)
	assert.Zero(t, recent.GetSales().GetPayments())
	assert.Nil(t, recent.GetTestWallet())
	assert.Nil(t, recent.GetLiveWallet())
	mail, err := funnel_query.NewPostgresQuery(db, nil).Funnel(ctx, []orders.Source{fundingMail})
	require.NoError(t, err)
	require.Len(t, mail.GetFunnels(), 1)
	assert.Zero(t, mail.GetFunnels()[0].GetOpened())
	assert.Zero(t, mail.GetFunnels()[0].GetPaid())
}
