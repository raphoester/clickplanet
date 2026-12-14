package postgres_wallet_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type xsolla struct {
	live     bool
	next     int64
	notice   wallet.XsollaNotice
	result   wallet.Result
	err      error
	searches int
}

func (g *xsolla) OpenTopUp(context.Context, wallet.TopUp) (checkouts.Page, error) {
	g.next++
	return checkouts.Page{Session: wallet.XsollaSession(g.live, g.next), URL: "https://pay.invalid"}, nil
}

func (g *xsolla) TopUpResult(context.Context, wallet.TopUp) (wallet.Result, error) {
	g.searches++
	return g.result, g.err
}

func (g *xsolla) Verify([]byte, string) (wallet.XsollaNotice, error) { return g.notice, nil }

func withXsolla(t *testing.T, f fixture) (*wallet.Service, *xsolla) {
	t.Helper()
	routes, err := wallet.NewRoutes([]wallet.Route{
		{Method: wallet.Paysafecard, Countries: []wallet.Country{"DE", "PL"}, Packs: []uint32{50, 125, 350, 1000}},
		{Method: wallet.PhoneCredit, Countries: []wallet.Country{"DE"}, Packs: []uint32{50, 125}},
	})
	require.NoError(t, err)
	g := &xsolla{live: f.catalog.LiveMode, result: wallet.Result{State: wallet.Pending}}
	return f.restart().WithXsolla(g, routes), g
}

func (f fixture) xsollaOrder(t *testing.T, s *wallet.Service, method wallet.Method, quantity uint32) wallet.TopUp {
	t.Helper()
	checkout := f.checkout(t, quantity)
	checkout.Method, checkout.Country = method, "DE"
	page, err := s.Create(t.Context(), checkout)
	require.NoError(t, err)
	require.NotEmpty(t, page.URL)
	return page.Order
}

func settlement(transaction int64) wallet.Settlement {
	return wallet.Settlement{
		Transaction: transaction, PaymentMethod: 57, PaymentMethodName: "paysafecard",
		Payment: wallet.Money{Amount: "19.02", Currency: "PLN"}, Payout: wallet.Money{Amount: "2.72", Currency: "EUR"},
		XsollaFee: wallet.Money{Amount: "0.95", Currency: "PLN"}, MethodFee: wallet.Money{Amount: "1.96", Currency: "PLN"},
	}
}

func paidNotice(o wallet.TopUp, transaction int64, at time.Time) wallet.XsollaNotice {
	return wallet.XsollaNotice{
		Kind: wallet.XsollaPaid, Order: o.ID, Session: o.Session, Quote: o.Quote, PaidAt: at, Settlement: settlement(transaction),
	}
}

func TestAnXsollaOrderKeepsItsMethodAndCountry(t *testing.T) {
	f := setup(t)
	s, _ := withXsolla(t, f)
	o := f.xsollaOrder(t, s, wallet.PhoneCredit, 50)

	kept, err := f.store.Order(t.Context(), o.ID)

	require.NoError(t, err)
	assert.Equal(t, wallet.PhoneCredit, kept.Method)
	assert.Equal(t, wallet.Country("DE"), kept.Country)
	assert.Equal(t, checkouts.SessionID("xs_test_order_1"), kept.Session)
	assert.Empty(t, kept.TaxCode)

	other := o
	other.Method = wallet.Paysafecard
	_, err = f.store.Reserve(t.Context(), other, wallet.Offer{})
	assert.ErrorIs(t, err, wallet.ErrMismatch)
	_, err = f.db.On(t.Context()).ExecContext(t.Context(), `UPDATE wallet_orders SET buyer_country='PL' WHERE id=$1`, o.ID)
	require.Error(t, err)
}

func TestTwoVoucherPagesForOnePackCanBeOpenAtOnce(t *testing.T) {
	f := setup(t)
	s, _ := withXsolla(t, f)
	first := f.xsollaOrder(t, s, wallet.Paysafecard, 125)
	second := f.xsollaOrder(t, s, wallet.Paysafecard, 125)
	card := f.open(t, 125)

	assert.NotEqual(t, first.ID, second.ID)
	assert.NotEqual(t, first.Session, second.Session)
	assert.Equal(t, wallet.Card, card.Method)
}

func TestTheDatabaseRefusesACardFreeOrderOutsideTheRules(t *testing.T) {
	f := setup(t)
	s, _ := withXsolla(t, f)
	o := f.xsollaOrder(t, s, wallet.Paysafecard, 50)
	for name, query := range map[string]string{
		"a Stripe tax code": `UPDATE wallet_orders SET tax_code='txcd_12345678' WHERE id=$1`,
		"a shortfall SKU":   `UPDATE wallet_orders SET sku='flag.week' WHERE id=$1`,
		"the largest pack":  `UPDATE wallet_orders SET quantity=3000,cents=6000 WHERE id=$1`,
		"a card":            `UPDATE wallet_orders SET payment_method='card' WHERE id=$1`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := f.db.On(t.Context()).ExecContext(t.Context(), query, o.ID)
			assert.Error(t, err)
		})
	}
}

func TestAPaidNoticeCreditsOnceAndKeepsXsollasFigures(t *testing.T) {
	f := setup(t)
	s, _ := withXsolla(t, f)
	o := f.xsollaOrder(t, s, wallet.Paysafecard, 125)
	g := &xsolla{notice: paidNotice(o, 1000000002, f.clock.Now())}
	s.WithXsolla(g, wallet.Routes{})

	for range 3 {
		_, err := s.ReceiveXsolla(t.Context(), nil, "signed")
		require.NoError(t, err)
	}

	f.balance(t, 125)
	order, kept, err := f.store.XsollaPayment(t.Context(), 1000000002)
	require.NoError(t, err)
	assert.Equal(t, o.ID, order.ID)
	assert.Equal(t, wallet.Settlement{
		Transaction: 1000000002, PaymentMethod: 57, PaymentMethodName: "paysafecard",
		Payment: wallet.Money{Amount: "19.0200", Currency: "PLN"}, Payout: wallet.Money{Amount: "2.7200", Currency: "EUR"},
		XsollaFee: wallet.Money{Amount: "0.9500", Currency: "PLN"}, MethodFee: wallet.Money{Amount: "1.9600", Currency: "PLN"},
	}, kept)
	_, err = f.db.On(t.Context()).ExecContext(t.Context(), `DELETE FROM wallet_xsolla_payments`)
	require.Error(t, err)
	_, _, err = f.store.XsollaPayment(t.Context(), 1)
	assert.ErrorIs(t, err, wallet.ErrUnpaid)
}

func TestAMissedNoticeHealsOnReturnAndTheLateNoticeAddsOnlyTheFigures(t *testing.T) {
	f := setup(t)
	s, g := withXsolla(t, f)
	o := f.xsollaOrder(t, s, wallet.Paysafecard, 50)
	g.result = wallet.Result{State: wallet.Paid, Intent: wallet.XsollaPayment(o.Session), LiveMode: new(bool)}

	healed, err := s.Order(t.Context(), f.buyer, o.ID)
	require.NoError(t, err)
	require.Equal(t, wallet.Paid, healed.State)
	f.balance(t, 50)

	f.clock.Advance(5 * time.Minute)
	g.notice = paidNotice(healed, 7, f.clock.Now())
	_, err = s.ReceiveXsolla(t.Context(), nil, "signed")
	require.NoError(t, err)

	f.balance(t, 50)
	_, kept, err := f.store.XsollaPayment(t.Context(), 7)
	require.NoError(t, err)
	assert.Equal(t, "2.7200", kept.Payout.Amount)
}

func TestRecoveryHealsAnOrderNobodyCameBackFor(t *testing.T) {
	f := setup(t)
	s, g := withXsolla(t, f)
	o := f.xsollaOrder(t, s, wallet.Paysafecard, 50)
	g.result = wallet.Result{State: wallet.Paid, Intent: wallet.XsollaPayment(o.Session), LiveMode: new(bool)}

	f.clock.Advance(3 * time.Hour)
	require.NoError(t, s.Recover(t.Context()))

	f.balance(t, 50)
}

func TestAVoucherPaidAfterShopClosedTheOrderStillCredits(t *testing.T) {
	f := setup(t)
	s, g := withXsolla(t, f)
	o := f.xsollaOrder(t, s, wallet.Paysafecard, 50)

	f.clock.Advance(27 * time.Hour)
	closed, err := s.Order(t.Context(), f.buyer, o.ID)
	require.NoError(t, err)
	require.Equal(t, wallet.Expired, closed.State)

	g.notice = paidNotice(o, 8, f.clock.Now())
	_, err = s.ReceiveXsolla(t.Context(), nil, "signed")
	require.NoError(t, err)

	f.balance(t, 50)
}

func TestRefundsAndCancellationTakeTheShekelsBackOnce(t *testing.T) {
	f := setup(t)
	s, _ := withXsolla(t, f)
	o := f.xsollaOrder(t, s, wallet.Paysafecard, 125)
	g := &xsolla{notice: paidNotice(o, 9, f.clock.Now())}
	s.WithXsolla(g, wallet.Routes{})
	_, err := s.ReceiveXsolla(t.Context(), nil, "signed")
	require.NoError(t, err)
	f.balance(t, 125)

	g.notice = wallet.XsollaNotice{
		Kind: wallet.XsollaPartialRefund, Transaction: 9, RefundID: "xs_partial_9_a",
		Refunded: wallet.Money{Amount: "9.51", Currency: "PLN"},
	}
	for range 2 {
		_, err = s.ReceiveXsolla(t.Context(), nil, "signed")
		require.NoError(t, err)
	}
	f.balance(t, 63)

	g.notice = wallet.XsollaNotice{Kind: wallet.XsollaRefunded, Transaction: 9}
	_, err = s.ReceiveXsolla(t.Context(), nil, "signed")
	require.NoError(t, err)
	f.balance(t, 0)

	g.notice = wallet.XsollaNotice{Kind: wallet.XsollaCanceled, Order: o.ID, Session: o.Session, Quote: o.Quote}
	_, err = s.ReceiveXsolla(t.Context(), nil, "signed")
	require.NoError(t, err)
	g.notice = paidNotice(o, 9, f.clock.Now())
	_, err = s.ReceiveXsolla(t.Context(), nil, "signed")
	require.NoError(t, err)
	f.balance(t, 0)
}

func TestARefundBeforeItsPaymentIsRetried(t *testing.T) {
	f := setup(t)
	s, _ := withXsolla(t, f)
	o := f.xsollaOrder(t, s, wallet.Paysafecard, 50)
	g := &xsolla{notice: wallet.XsollaNotice{Kind: wallet.XsollaRefunded, Transaction: 10}}
	s.WithXsolla(g, wallet.Routes{})

	_, err := s.ReceiveXsolla(t.Context(), nil, "signed")
	require.ErrorIs(t, err, wallet.ErrUnpaid)

	g.notice = paidNotice(o, 10, f.clock.Now())
	_, err = s.ReceiveXsolla(t.Context(), nil, "signed")
	require.NoError(t, err)
	g.notice = wallet.XsollaNotice{Kind: wallet.XsollaRefunded, Transaction: 10}
	_, err = s.ReceiveXsolla(t.Context(), nil, "signed")
	require.NoError(t, err)
	f.balance(t, 0)
}

func TestACardOrderTakesNoXsollaFigures(t *testing.T) {
	f := setup(t)
	o := f.open(t, 50)
	result := f.paid()
	result.Settlement = settlement(11)

	err := f.store.Apply(t.Context(), o, result)

	assert.ErrorIs(t, err, wallet.ErrMismatch)
	f.balance(t, 0)
}

func TestAnOpenVoucherOrderIsCheckedEveryHalfHourAfterItsPage(t *testing.T) {
	f := setup(t)
	s, _ := withXsolla(t, f)
	o := f.xsollaOrder(t, s, wallet.Paysafecard, 50)
	late := f.clock.Now().Add(3 * time.Hour)

	due, err := f.store.Due(t.Context(), late)
	require.NoError(t, err)
	require.Equal(t, []wallet.Work{{ID: o.ID, Buyer: f.buyer, Xsolla: true}}, due)

	var next time.Time
	require.NoError(t, f.db.On(t.Context()).QueryRowContext(t.Context(),
		`SELECT check_at FROM wallet_orders WHERE id=$1`, o.ID).Scan(&next))
	assert.WithinDuration(t, late.Add(30*time.Minute), next, time.Second)
}

func (f fixture) live() fixture {
	f.catalog.LiveMode = true
	f.store = f.store.InMode(true)
	f.taxCode = "txcd_12345678"
	f.buyer = orders.AccountID(uuid.New())
	f.Service = f.restart()
	return f
}

func TestSandboxAndLiveCanShareAnXsollaNumber(t *testing.T) {
	sandbox := setup(t)
	live := sandbox.live()
	for _, f := range []fixture{sandbox, live} {
		s, _ := withXsolla(t, f)
		o := f.xsollaOrder(t, s, wallet.Paysafecard, 125)
		g := &xsolla{live: f.catalog.LiveMode, notice: paidNotice(o, 1000000002, f.clock.Now())}
		g.notice.LiveMode = f.catalog.LiveMode
		s.WithXsolla(g, wallet.Routes{})

		_, err := s.ReceiveXsolla(t.Context(), nil, "signed")

		require.NoError(t, err)
		f.balance(t, 125)
	}
	for _, f := range []fixture{sandbox, live} {
		order, _, err := f.store.XsollaPayment(t.Context(), 1000000002)
		require.NoError(t, err)
		assert.Equal(t, f.catalog.LiveMode, order.LiveMode)
		assert.Equal(t, f.buyer, order.Buyer)
	}
}

func TestANoticeAndRecoveryAtOnceCreditOnce(t *testing.T) {
	for range 5 {
		f := setup(t)
		s, g := withXsolla(t, f)
		o := f.xsollaOrder(t, s, wallet.Paysafecard, 50)
		g.notice = paidNotice(o, 12, f.clock.Now())
		g.result = wallet.Result{State: wallet.Paid, Intent: wallet.XsollaPayment(o.Session), LiveMode: new(bool)}
		f.clock.Advance(3 * time.Hour)

		start := make(chan struct{})
		var wg sync.WaitGroup
		errs := make([]error, 2)
		wg.Go(func() {
			<-start
			_, errs[0] = s.ReceiveXsolla(t.Context(), nil, "signed")
		})
		wg.Go(func() {
			<-start
			errs[1] = s.Recover(t.Context())
		})
		close(start)
		wg.Wait()

		require.NoError(t, errs[0])
		require.NoError(t, errs[1])
		f.balance(t, 50)
		_, kept, err := f.store.XsollaPayment(t.Context(), 12)
		require.NoError(t, err)
		assert.Equal(t, "2.7200", kept.Payout.Amount)
	}
}

func TestAnOrderXsollaSellsAtAnotherPriceStopsBeingSearched(t *testing.T) {
	f := setup(t)
	s, g := withXsolla(t, f)
	o := f.xsollaOrder(t, s, wallet.Paysafecard, 125)
	g.err = wallet.ErrMismatch

	f.clock.Advance(3 * time.Hour)
	err := s.Recover(t.Context())
	assert.ErrorIs(t, err, wallet.ErrUnsettled)
	assert.ErrorContains(t, err, string(o.ID))
	for range 4 {
		f.clock.Advance(time.Hour)
		require.NoError(t, s.Recover(t.Context()))
	}

	assert.Equal(t, 1, g.searches)
	kept, err := f.store.Order(t.Context(), o.ID)
	require.NoError(t, err)
	assert.Equal(t, wallet.Expired, kept.State)
}

func TestPartialRefundsThatAddUpToThePaymentReverseItAll(t *testing.T) {
	for name, amounts := range map[string][]string{
		"three thirds that round down":    {"6.34", "6.34", "6.34"},
		"refunds that add up past it":     {"6.35", "6.35", "6.35"},
		"the whole payment in one notice": {"19.02"},
	} {
		t.Run(name, func(t *testing.T) {
			f := setup(t)
			s, _ := withXsolla(t, f)
			o := f.xsollaOrder(t, s, wallet.Paysafecard, 125)
			g := &xsolla{notice: paidNotice(o, 21, f.clock.Now())}
			s.WithXsolla(g, wallet.Routes{})
			_, err := s.ReceiveXsolla(t.Context(), nil, "signed")
			require.NoError(t, err)

			for i, amount := range amounts {
				g.notice = wallet.XsollaNotice{
					Kind: wallet.XsollaPartialRefund, Order: o.ID, Transaction: 21, RefundID: fmt.Sprintf("xs_partial_21_%d", i),
					Refunded: wallet.Money{Amount: amount, Currency: "PLN"},
				}
				_, err := s.ReceiveXsolla(t.Context(), nil, "signed")
				require.NoError(t, err, amount)
			}

			kept, err := f.store.Order(t.Context(), o.ID)
			require.NoError(t, err)
			assert.Equal(t, wallet.Reversed, kept.State)
			assert.Equal(t, o.Quote.Cents, kept.RefundedCents)
			f.balance(t, 0)
		})
	}
}

func TestASettledVoucherOrderIsNotSearchedForEver(t *testing.T) {
	f := setup(t)
	s, _ := withXsolla(t, f)
	o := f.xsollaOrder(t, s, wallet.Paysafecard, 125)
	g := &xsolla{notice: paidNotice(o, 13, f.clock.Now())}
	s.WithXsolla(g, wallet.Routes{})
	_, err := s.ReceiveXsolla(t.Context(), nil, "signed")
	require.NoError(t, err)
	checkAt := func() time.Time {
		var at time.Time
		require.NoError(t, f.db.On(t.Context()).QueryRowContext(t.Context(),
			`SELECT check_at FROM wallet_orders WHERE id=$1`, o.ID).Scan(&at))
		return at
	}
	never := func() bool {
		var never bool
		require.NoError(t, f.db.On(t.Context()).QueryRowContext(t.Context(),
			`SELECT check_at='infinity' FROM wallet_orders WHERE id=$1`, o.ID).Scan(&never))
		return never
	}
	claim := func(at time.Time) []wallet.Work {
		_, err := f.db.On(t.Context()).ExecContext(t.Context(), `UPDATE wallet_orders SET check_at=$2 WHERE id=$1`, o.ID, at)
		require.NoError(t, err)
		due, err := f.store.Due(t.Context(), at)
		require.NoError(t, err)
		return due
	}

	soon := f.clock.Now().Add(30 * 24 * time.Hour)
	assert.Equal(t, []wallet.Work{{ID: o.ID, Buyer: f.buyer, Xsolla: true}}, claim(soon))
	assert.WithinDuration(t, soon.Add(24*time.Hour), checkAt(), time.Second, "searched daily while a refund can come")

	claim(f.clock.Now().Add(181 * 24 * time.Hour))
	assert.True(t, never(), "then never again")

	g.notice = wallet.XsollaNotice{Kind: wallet.XsollaRefunded, Transaction: 13}
	_, err = s.ReceiveXsolla(t.Context(), nil, "signed")
	require.NoError(t, err)
	claim(soon)
	assert.True(t, never(), "a fully refunded one is done")
}

const beforeXsolla = 20261213151812

func TestTheXsollaMigrationGoesDownOnlyWithoutCardFreeOrders(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	card := f.open(t, 50)
	require.NoError(t, f.store.Apply(ctx, card, f.paid()))

	require.NoError(t, f.db.MigrateTo(ctx, migrations.FS, beforeXsolla))
	var count int
	require.NoError(t, f.db.On(ctx).QueryRowContext(ctx, `SELECT count(*) FROM wallet_orders`).Scan(&count))
	assert.Equal(t, 1, count, "card orders stay")
	_, err := f.db.On(ctx).ExecContext(ctx, `SELECT payment_method FROM wallet_orders`)
	require.Error(t, err)

	require.NoError(t, f.db.MigrateTo(ctx, migrations.FS, 20261214064949))
	s, _ := withXsolla(t, f)
	f.xsollaOrder(t, s, wallet.Paysafecard, 50)
	require.ErrorContains(t, f.db.MigrateTo(ctx, migrations.FS, beforeXsolla), "Cannot remove card-free Shekel orders")
}
