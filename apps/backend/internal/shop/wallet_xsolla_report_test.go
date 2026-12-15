package shop_test

import (
	"fmt"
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

func TestTheFunnelCountsCheckoutsAndRevenueByMethod(t *testing.T) {
	ctx := t.Context()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	start := time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC)
	clock := cptime.NewFixedClock(start)
	pay := payer(t, postgres_wallet.New(db), start, false)
	record := record_journey_handler.New(postgres_journey_store.New(db, clock, slog.Default()), true)
	checkout := func(buyer orders.AccountID, method shopv1.WalletPaymentMethod) {
		t.Helper()
		_, err := record.RecordJourney(cpctx.AddLinkedToContext(cpctx.AddAccountToContext(ctx, buyer.String())),
			connect.NewRequest(&shopv1.RecordJourneyRequest{
				EventId: uuid.NewString(), JourneyId: uuid.NewString(), Event: "checkout", Product: "shekels",
				Device: "android", Source: "unknown", Method: method,
			}))
		require.NoError(t, err)
	}
	first, second := orders.AccountID(uuid.New()), orders.AccountID(uuid.New())
	checkout(first, shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_CARD)
	checkout(first, shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_PAYSAFECARD)
	checkout(second, shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_PAYSAFECARD)
	checkout(second, shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_UNSPECIFIED)
	pay(first, wallet.Card, 50, wallet.Settlement{})
	pay(first, wallet.Paysafecard, 50, wallet.Settlement{
		Transaction: 1, PaymentMethod: 57, PaymentMethodName: "paysafecard", Payment: euros("2"), Payout: euros("1.37"), XsollaFee: euros("0.10"), MethodFee: euros("0.20"),
	})
	pay(second, wallet.Paysafecard, 125, wallet.Settlement{
		Transaction: 2, PaymentMethod: 57, PaymentMethodName: "paysafecard", Payment: euros("4"), Payout: euros("2.74"), XsollaFee: euros("0.20"), MethodFee: euros("0.41"),
	})

	clock.Advance(time.Hour)
	funnel, err := journey_query.NewPostgresQuery(db, clock, proto.Bool(false)).Funnel(ctx, &shopv1.GetJourneyFunnelRequest{Days: 1})
	require.NoError(t, err)

	sameMessages(t, []*shopv1.JourneyMethod{
		{Method: shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_CARD, Accounts: 1, Interactions: 1},
		{Method: shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_PAYSAFECARD, Accounts: 2, Interactions: 2},
	}, funnel.GetMethods())
	sameMessages(t, []*shopv1.WalletMethodFunding{
		{Method: shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_CARD, TopUps: 1, GrossEurCents: 200},
		{
			Method: shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_PAYSAFECARD, TopUps: 2, GrossEurCents: 600,
			Xsolla: []*shopv1.XsollaPayouts{{
				PayoutCurrency: "EUR", Payout: "4.1100", XsollaFeeCurrency: "EUR", XsollaFee: "0.3000",
				MethodFeeCurrency: "EUR", MethodFee: "0.6100", Payments: 2,
				PaidMethodId: 57, PaidMethodName: "paysafecard",
			}},
		},
	}, funnel.GetTestWallet().GetFunding().GetMethods())
}

func TestXsollaPayoutsLeaveOutWhatXsollaGaveBack(t *testing.T) {
	ctx := t.Context()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	start := time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC)
	store := postgres_wallet.New(db)
	pay := payer(t, store, start, false)
	euros := func(amount string) wallet.Money { return wallet.Money{Amount: amount, Currency: "EUR"} }
	paid := func(transaction int64, payout string) wallet.Settlement {
		return wallet.Settlement{
			Transaction: transaction, PaymentMethod: 57, PaymentMethodName: "paysafecard", Payment: euros("2"),
			Payout: euros(payout), XsollaFee: euros("0.10"), MethodFee: euros("0.20"),
		}
	}
	for transaction, payout := range map[int64]string{1: "1.37", 2: "1.37", 3: "1.37"} {
		pay(orders.AccountID(uuid.New()), wallet.Paysafecard, 50, paid(transaction, payout))
	}
	reverse := func(transaction int64, r wallet.Reversal) {
		t.Helper()
		r.Provider, r.At = wallet.Xsolla, start
		r.Intent = wallet.XsollaPayment(checkouts.SessionID(fmt.Sprintf("xs_order_%d", transaction)))
		_, err := store.Reverse(ctx, r)
		require.NoError(t, err)
	}
	reverse(2, wallet.Reversal{Cents: 200})
	reverse(3, wallet.Reversal{Refunds: []wallet.Refund{{ID: "xs_partial_3_a", Cents: 50}}})

	funnel, err := journey_query.NewPostgresQuery(db, cptime.NewFixedClock(start.Add(time.Hour)), proto.Bool(false)).
		Funnel(ctx, &shopv1.GetJourneyFunnelRequest{Days: 1})
	require.NoError(t, err)

	methods := funnel.GetTestWallet().GetFunding().GetMethods()
	require.Len(t, methods, 1)
	require.Len(t, methods[0].GetXsolla(), 1)
	assert.Equal(t, "2.3975", methods[0].GetXsolla()[0].GetPayout(), "all of one, none of the refunded one, three quarters of the last")
	assert.EqualValues(t, 3, methods[0].GetXsolla()[0].GetPayments())
}

func TestTheMonthlyReportCountsOnlyCardTopUpsAsOurCharges(t *testing.T) {
	ctx := t.Context()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	start := time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC)
	pay := payer(t, postgres_wallet.New(db).InMode(true), start, true)
	buyer := orders.AccountID(uuid.New())
	pay(buyer, wallet.Card, 125, wallet.Settlement{})
	pay(buyer, wallet.Epin, 50, wallet.Settlement{
		Transaction: 3, PaymentMethod: 3058, PaymentMethodName: "E-pin", Payment: wallet.Money{Amount: "117.48", Currency: "TRY"},
		Payout: euros("1.27"), XsollaFee: wallet.Money{Amount: "5.87", Currency: "TRY"},
		MethodFee: wallet.Money{Amount: "17.63", Currency: "TRY"},
	})

	report, err := report_query.NewPostgresQuery(db, new(true)).Report(ctx, start)
	require.NoError(t, err)

	require.Len(t, report.GetCurrencies(), 1)
	assert.EqualValues(t, 400, report.GetCurrencies()[0].GetGross())
	assert.EqualValues(t, 1, report.GetCurrencies()[0].GetCharges())
	assert.EqualValues(t, 1, report.GetPayers())
	assert.Zero(t, report.GetRepeatBuyers())
	funding := report.GetLiveWallet().GetFunding()
	assert.EqualValues(t, 600, funding.GetGrossEurCents())
	sameMessages(t, []*shopv1.WalletMethodFunding{
		{Method: shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_CARD, TopUps: 1, GrossEurCents: 400},
		{
			Method: shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_EPIN, TopUps: 1, GrossEurCents: 200,
			Xsolla: []*shopv1.XsollaPayouts{{
				PayoutCurrency: "EUR", Payout: "1.2700", XsollaFeeCurrency: "TRY", XsollaFee: "5.8700",
				MethodFeeCurrency: "TRY", MethodFee: "17.6300", Payments: 1,
				PaidMethodId: 3058, PaidMethodName: "E-pin",
			}},
		},
	}, funding.GetMethods())
}

func euros(amount string) wallet.Money { return wallet.Money{Amount: amount, Currency: "EUR"} }

// payer pays a top-up at start: by card through Stripe, or by a card-free method through Xsolla's settlement.
func payer(t *testing.T, store postgres_wallet.Store, start time.Time, live bool,
) func(orders.AccountID, wallet.Method, uint32, wallet.Settlement) {
	t.Helper()
	return func(buyer orders.AccountID, method wallet.Method, quantity uint32, s wallet.Settlement) {
		t.Helper()
		ctx := t.Context()
		quote, err := wallet.Price(quantity)
		require.NoError(t, err)
		o := wallet.TopUp{
			ID: wallet.ID(uuid.NewString()), RequestID: uuid.NewString(), Buyer: buyer, Quote: quote, AgreedAt: start,
			Method: method, Country: "DE", LiveMode: live,
		}
		if live && method == wallet.Card {
			o.TaxCode = "txcd_10000000"
		}
		o, err = store.Reserve(ctx, o, wallet.Offer{}, wallet.Tariff{})
		require.NoError(t, err)
		intent := payments.IntentID("pi_" + string(o.ID))
		o.Session = checkouts.SessionID("cs_" + string(o.ID))
		if method != wallet.Card {
			o.Session = checkouts.SessionID(fmt.Sprintf("xs_order_%d", s.Transaction))
			intent = wallet.XsollaPayment(o.Session)
		}
		require.NoError(t, store.Bind(ctx, o, start))
		require.NoError(t, store.Apply(ctx, o, wallet.Result{
			State: wallet.Paid, Intent: intent, PaidAt: start, LiveMode: proto.Bool(live), Settlement: s,
		}))
	}
}

func sameMessages[T proto.Message](t *testing.T, want, got []T) {
	t.Helper()
	require.Len(t, got, len(want))
	for i := range want {
		assert.True(t, proto.Equal(want[i], got[i]), "want %v, got %v", want[i], got[i])
	}
}
