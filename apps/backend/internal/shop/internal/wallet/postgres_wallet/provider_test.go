package postgres_wallet_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type xsolla struct {
	next   int64
	notice wallet.XsollaNotice
	result wallet.Result
}

func (g *xsolla) OpenTopUp(context.Context, wallet.TopUp) (checkouts.Page, error) {
	g.next++
	return checkouts.Page{Session: checkouts.SessionID("xs_order_" + strconv.FormatInt(g.next, 10)), URL: "https://pay.invalid"}, nil
}

func (g *xsolla) TopUpResult(context.Context, wallet.TopUp) (wallet.Result, error) {
	return g.result, nil
}

func (g *xsolla) Verify([]byte, string) (wallet.XsollaNotice, error) { return g.notice, nil }

func withXsolla(t *testing.T, f fixture) (*wallet.Service, *xsolla) {
	t.Helper()
	routes, err := wallet.NewRoutes([]wallet.Route{
		{Method: wallet.Paysafecard, Countries: []wallet.Country{"DE", "PL"}, Packs: []uint32{50, 125, 350, 1000}},
		{Method: wallet.PhoneCredit, Countries: []wallet.Country{"DE"}, Packs: []uint32{50, 125}},
	})
	require.NoError(t, err)
	g := &xsolla{result: wallet.Result{State: wallet.Pending}}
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
		Transaction: transaction, PaymentMethod: 57,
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
	assert.Equal(t, checkouts.SessionID("xs_order_1"), kept.Session)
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
		Transaction: 1000000002, PaymentMethod: 57,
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
	require.Equal(t, []wallet.Work{{ID: o.ID, Buyer: f.buyer}}, due)

	var next time.Time
	require.NoError(t, f.db.On(t.Context()).QueryRowContext(t.Context(),
		`SELECT check_at FROM wallet_orders WHERE id=$1`, o.ID).Scan(&next))
	assert.WithinDuration(t, late.Add(30*time.Minute), next, time.Second)
}
