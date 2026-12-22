package wallet_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

var (
	now   = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	small = wallet.Quote{Quantity: 50, Cents: 200}
	euros = wallet.Quote{Quantity: 125, Cents: 400}
)

type xsolla struct {
	notice    wallet.XsollaNotice
	err       error
	searchErr error
	result    wallet.Result
	opened    []wallet.TopUp
	checked   int
}

func (g *xsolla) OpenTopUp(_ context.Context, order wallet.TopUp) (checkouts.Page, error) {
	g.opened = append(g.opened, order)
	return checkouts.Page{Session: "xs_order_77", URL: "https://pay.example/x"}, nil
}

func (g *xsolla) TopUpResult(context.Context, wallet.TopUp) (wallet.Result, error) {
	g.checked++
	return g.result, g.searchErr
}

func (g *xsolla) Verify([]byte, string) (wallet.XsollaNotice, error) { return g.notice, g.err }

type store struct {
	wallet.Store
	order     wallet.TopUp
	missing   bool
	payment   wallet.Settlement
	applied   []wallet.Result
	reversals []wallet.Reversal
	binds     int
	applyErr  error
}

func (s *store) Reserve(_ context.Context, o wallet.TopUp, _ wallet.Offer, _ wallet.Tariff) (wallet.TopUp, error) {
	if s.order.ID != "" && s.order.RequestID == o.RequestID {
		return s.order, nil
	}
	s.order = o
	return o, nil
}

func (s *store) Bind(_ context.Context, o wallet.TopUp, _ time.Time) error {
	s.binds++
	s.order = o
	return nil
}

func (s *store) Order(context.Context, wallet.ID) (wallet.TopUp, error) {
	if s.missing {
		return wallet.TopUp{}, wallet.ErrUnknown
	}
	return s.order, nil
}

func (s *store) Apply(_ context.Context, _ wallet.TopUp, r wallet.Result) error {
	if s.applyErr != nil {
		return s.applyErr
	}
	s.applied = append(s.applied, r)
	return nil
}

func (s *store) Reverse(_ context.Context, r wallet.Reversal) (bool, error) {
	s.reversals = append(s.reversals, r)
	return true, nil
}

func (s *store) XsollaPayment(context.Context, int64) (wallet.TopUp, wallet.Settlement, error) {
	if !s.payment.Recorded() {
		return wallet.TopUp{}, wallet.Settlement{}, wallet.ErrUnpaid
	}
	return s.order, s.payment, nil
}

func routes(t *testing.T) wallet.Routes {
	t.Helper()
	r, err := wallet.NewRoutes([]wallet.Route{
		{Method: wallet.Paysafecard, Countries: []wallet.Country{"PL", "DE"}, Packs: []uint32{50, 125, 350, 1000}},
		{Method: wallet.PhoneCredit, Countries: []wallet.Country{"DE"}, Packs: []uint32{50, 125}},
	})
	require.NoError(t, err)
	return r
}

func service(t *testing.T, s wallet.Store, g wallet.XsollaGateway) (*wallet.Service, *cptime.FixedClock) {
	t.Helper()
	clock := cptime.NewFixedClock(now)
	return wallet.New(clock, cosmetics.Catalog{}, s, nil, nil).InMode(false).WithXsolla(g, routes(t)), clock
}

func pending(method wallet.Method) wallet.TopUp {
	return wallet.TopUp{
		ID: wallet.ID(uuid.NewString()), Method: method, Country: "DE", Buyer: orders.AccountID(uuid.New()),
		RequestID: uuid.NewString(), Quote: small, AgreedAt: now, State: wallet.Pending, Session: "xs_order_77",
	}
}

func TestPaymentMethodsFollowTheOperatorsRoutes(t *testing.T) {
	s, _ := service(t, &store{}, &xsolla{})
	big := wallet.Quote{Quantity: 1000, Cents: 2400}
	largest := wallet.Quote{Quantity: 3000, Cents: 6000}

	assert.Equal(t, []wallet.Method{wallet.Card, wallet.Paysafecard, wallet.PhoneCredit}, s.PaymentMethods(small, "DE"))
	assert.Equal(t, []wallet.Method{wallet.Card, wallet.Paysafecard}, s.PaymentMethods(big, "DE"))
	assert.Equal(t, []wallet.Method{wallet.Card, wallet.Paysafecard}, s.PaymentMethods(small, "PL"))
	assert.Equal(t, []wallet.Method{wallet.Card}, s.PaymentMethods(largest, "DE"))
	assert.Equal(t, []wallet.Method{wallet.Card}, s.PaymentMethods(small, "TR"))
	assert.Equal(t, []wallet.Method{wallet.Card}, s.PaymentMethods(small, ""))

	s.WithoutNewXsollaOrders(&xsolla{})
	assert.Equal(t, []wallet.Method{wallet.Card}, s.PaymentMethods(small, "DE"))
}

func TestNewRoutesRefusesWhatCannotBeSoldWithoutACard(t *testing.T) {
	for name, route := range map[string]wallet.Route{
		"card":            {Method: wallet.Card, Countries: []wallet.Country{"DE"}, Packs: []uint32{50}},
		"unknown method":  {Method: "bank", Countries: []wallet.Country{"DE"}, Packs: []uint32{50}},
		"largest pack":    {Method: wallet.Epin, Countries: []wallet.Country{"TR"}, Packs: []uint32{3000}},
		"no such pack":    {Method: wallet.Epin, Countries: []wallet.Country{"TR"}, Packs: []uint32{60}},
		"lower case":      {Method: wallet.Epin, Countries: []wallet.Country{"tr"}, Packs: []uint32{50}},
		"unknown country": {Method: wallet.Epin, Countries: []wallet.Country{"XX"}, Packs: []uint32{50}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := wallet.NewRoutes([]wallet.Route{route})
			assert.ErrorIs(t, err, wallet.ErrRoute)
		})
	}
	twice := wallet.Route{Method: wallet.Epin, Countries: []wallet.Country{"TR"}, Packs: []uint32{50}}
	_, err := wallet.NewRoutes([]wallet.Route{twice, twice})
	assert.ErrorIs(t, err, wallet.ErrRoute)
}

func TestCreateOpensOnePayStationPageForAnOfferedMethod(t *testing.T) {
	kept := &store{}
	gateway := &xsolla{}
	s, _ := service(t, kept, gateway)
	s.WithTaxCode("txcd_10000000")
	checkout := wallet.Checkout{
		Method: wallet.PhoneCredit, Country: "DE", Buyer: orders.AccountID(uuid.New()), RequestID: uuid.NewString(),
		Quote: small, StartsNow: true,
	}

	first, err := s.Create(t.Context(), checkout)
	require.NoError(t, err)
	again, err := s.Create(t.Context(), checkout)
	require.NoError(t, err)

	assert.Equal(t, "https://pay.example/x", first.URL)
	assert.Empty(t, again.URL)
	require.Len(t, gateway.opened, 1)
	assert.Equal(t, wallet.Country("DE"), gateway.opened[0].Country)
	assert.Empty(t, gateway.opened[0].TaxCode)
	assert.Equal(t, 1, kept.binds)
}

func TestCreateRefusesAMethodTheBuyerWasNotOffered(t *testing.T) {
	base := wallet.Checkout{
		Method: wallet.PhoneCredit, Country: "DE", Buyer: orders.AccountID(uuid.New()), Quote: small, StartsNow: true,
	}
	for name, change := range map[string]func(*wallet.Checkout){
		"other country":   func(c *wallet.Checkout) { c.Country = "PL" },
		"unknown country": func(c *wallet.Checkout) { c.Country = "" },
		"larger pack":     func(c *wallet.Checkout) { c.Quote = wallet.Quote{Quantity: 350, Cents: 980} },
		"a shortfall":     func(c *wallet.Checkout) { c.SKU = "flag.week" },
	} {
		t.Run(name, func(t *testing.T) {
			checkout := base
			checkout.RequestID = uuid.NewString()
			change(&checkout)
			s, _ := service(t, &store{}, &xsolla{})
			_, err := s.Create(t.Context(), checkout)
			assert.ErrorIs(t, err, wallet.ErrUnavailable)
		})
	}
	t.Run("switch off", func(t *testing.T) {
		checkout := base
		checkout.RequestID = uuid.NewString()
		s, _ := service(t, &store{}, &xsolla{})
		s.WithoutNewXsollaOrders(&xsolla{})
		_, err := s.Create(t.Context(), checkout)
		assert.ErrorIs(t, err, wallet.ErrUnavailable)
	})
	t.Run("unknown method", func(t *testing.T) {
		checkout := base
		checkout.RequestID, checkout.Method = uuid.NewString(), "bank"
		s, _ := service(t, &store{}, &xsolla{})
		_, err := s.Create(t.Context(), checkout)
		assert.ErrorIs(t, err, wallet.ErrInvalid)
	})
}

func TestUserValidationAcceptsOnlyAnOpenXsollaOrder(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*store)
		late   time.Duration
		want   error
	}{
		"open":           {change: func(*store) {}},
		"a day later":    {change: func(*store) {}, late: 25 * time.Hour},
		"unknown":        {change: func(s *store) { s.missing = true }, want: wallet.ErrUnknown},
		"paid":           {change: func(s *store) { s.order.State = wallet.Paid }, want: wallet.ErrUnknown},
		"card":           {change: func(s *store) { s.order.Method = wallet.Card }, want: wallet.ErrUnknown},
		"live":           {change: func(s *store) { s.order.LiveMode = true }, want: wallet.ErrUnknown},
		"abandoned page": {change: func(*store) {}, late: 26 * time.Hour, want: wallet.ErrUnknown},
	} {
		t.Run(name, func(t *testing.T) {
			kept := &store{order: pending(wallet.Paysafecard)}
			tc.change(kept)
			s, clock := service(t, kept, &xsolla{notice: wallet.XsollaNotice{Kind: wallet.XsollaUser, Order: kept.order.ID}})
			clock.Advance(tc.late)

			_, err := s.ReceiveXsolla(t.Context(), nil, "signed")

			if tc.want == nil {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, tc.want)
			}
			assert.Empty(t, kept.applied)
		})
	}
}

func TestAPaidNoticeSettlesTheOrderItNames(t *testing.T) {
	kept := &store{order: pending(wallet.Paysafecard)}
	settlement := wallet.Settlement{Transaction: 9, PaymentMethod: 57, Payout: wallet.Money{Amount: "1.37", Currency: "EUR"}}
	paidAt := now.Add(-time.Minute)
	s, _ := service(t, kept, &xsolla{notice: wallet.XsollaNotice{
		Kind: wallet.XsollaPaid, Order: kept.order.ID, Session: "xs_order_77", Quote: small, PaidAt: paidAt, Settlement: settlement,
	}})

	_, err := s.ReceiveXsolla(t.Context(), nil, "signed")

	require.NoError(t, err)
	live := false
	assert.Equal(t, []wallet.Result{{
		State: wallet.Paid, Intent: "xs_payment_77", PaidAt: paidAt, VerifiedAt: now, LiveMode: &live, Settlement: settlement,
	}}, kept.applied)
}

func TestANoticeThatDoesNotMatchItsOrderChangesNothing(t *testing.T) {
	for name, change := range map[string]func(*wallet.XsollaNotice, *store){
		"other Xsolla order": func(n *wallet.XsollaNotice, _ *store) { n.Session = "xs_order_78" },
		"other pack":         func(n *wallet.XsollaNotice, _ *store) { n.Quote = euros },
		"card order":         func(_ *wallet.XsollaNotice, s *store) { s.order.Method = wallet.Card },
		"order not opened":   func(_ *wallet.XsollaNotice, s *store) { s.order.Session = "" },
		"live notice":        func(n *wallet.XsollaNotice, _ *store) { n.LiveMode = true },
	} {
		t.Run(name, func(t *testing.T) {
			kept := &store{order: pending(wallet.Paysafecard)}
			n := wallet.XsollaNotice{Kind: wallet.XsollaPaid, Order: kept.order.ID, Session: "xs_order_77", Quote: small}
			change(&n, kept)
			s, _ := service(t, kept, &xsolla{notice: n})

			_, err := s.ReceiveXsolla(t.Context(), nil, "signed")

			assert.ErrorIs(t, err, wallet.ErrMismatch)
			assert.ErrorIs(t, err, wallet.ErrUnsettled, "Xsolla took the money: the operator must refund it")
			assert.Empty(t, kept.applied)
			assert.Empty(t, kept.reversals)
		})
	}
}

func TestAPaidNoticeTheGatewayRefusesIsUnsettled(t *testing.T) {
	kept := &store{order: pending(wallet.Paysafecard)}
	notice := wallet.XsollaNotice{Kind: wallet.XsollaPaid, Order: kept.order.ID, Session: "xs_order_77", Transaction: 9}
	s, _ := service(t, kept, &xsolla{notice: notice, err: wallet.ErrInvalid})

	n, err := s.ReceiveXsolla(t.Context(), nil, "signed")

	assert.ErrorIs(t, err, wallet.ErrUnsettled)
	assert.ErrorIs(t, err, wallet.ErrInvalid)
	assert.Equal(t, notice, n, "the operator is told which order and transaction")
	assert.Empty(t, kept.applied)
}

func TestAFaultOnShopsSideIsNeverFinal(t *testing.T) {
	kept := &store{order: pending(wallet.Paysafecard), applyErr: errors.New("database is down")}
	s, _ := service(t, kept, &xsolla{notice: wallet.XsollaNotice{
		Kind: wallet.XsollaPaid, Order: kept.order.ID, Session: "xs_order_77", Quote: small, PaidAt: now,
	}})

	_, err := s.ReceiveXsolla(t.Context(), nil, "signed")

	require.Error(t, err)
	assert.NotErrorIs(t, err, wallet.ErrUnsettled)
	assert.NotErrorIs(t, err, wallet.ErrInvalid)
	assert.NotErrorIs(t, err, wallet.ErrMismatch)
}

func TestAnUnknownOrderPaidIsUnsettled(t *testing.T) {
	kept := &store{missing: true}
	s, _ := service(t, kept, &xsolla{notice: wallet.XsollaNotice{
		Kind: wallet.XsollaPaid, Order: wallet.ID(uuid.NewString()), Session: "xs_order_77", Quote: small,
	}})

	_, err := s.ReceiveXsolla(t.Context(), nil, "signed")

	assert.ErrorIs(t, err, wallet.ErrUnknown)
	assert.ErrorIs(t, err, wallet.ErrUnsettled)
}

func TestABadSignatureReachesNoOrder(t *testing.T) {
	kept := &store{order: pending(wallet.Paysafecard)}
	s, _ := service(t, kept, &xsolla{err: wallet.ErrSignature})

	_, err := s.ReceiveXsolla(t.Context(), nil, "forged")

	assert.ErrorIs(t, err, wallet.ErrSignature)
	assert.NotErrorIs(t, err, wallet.ErrUnsettled)
	assert.Empty(t, kept.applied)
}

func TestCancellationAndRefundsTakeTheShekelsBack(t *testing.T) {
	paid := pending(wallet.PhoneCredit)
	paid.State, paid.Quote = wallet.Paid, euros
	for name, tc := range map[string]struct {
		notice  wallet.XsollaNotice
		payment wallet.Money
		want    wallet.Reversal
	}{
		"canceled order": {
			notice: wallet.XsollaNotice{Kind: wallet.XsollaCanceled, Order: paid.ID, Session: "xs_order_77", Quote: euros},
			want:   wallet.Reversal{Provider: wallet.Xsolla, Intent: "xs_payment_77", Cents: 400, At: now},
		},
		"full refund": {
			notice: wallet.XsollaNotice{Kind: wallet.XsollaRefunded, Transaction: 9},
			want:   wallet.Reversal{Provider: wallet.Xsolla, Intent: "xs_payment_77", Cents: 400, At: now},
		},
		"partial refund in euros": {
			notice: wallet.XsollaNotice{
				Kind: wallet.XsollaPartialRefund, Transaction: 9, RefundID: "xs_partial_9_a",
				Refunded: wallet.Money{Amount: "1", Currency: "EUR"},
			},
			payment: wallet.Money{Amount: "19.02", Currency: "PLN"},
			want: wallet.Reversal{
				Provider: wallet.Xsolla, Intent: "xs_payment_77", At: now, Refunds: []wallet.Refund{{ID: "xs_partial_9_a", Cents: 100}},
			},
		},
		"partial refund in what the buyer paid": {
			notice: wallet.XsollaNotice{
				Kind: wallet.XsollaPartialRefund, Transaction: 9, RefundID: "xs_partial_9_b",
				Refunded: wallet.Money{Amount: "9.51", Currency: "PLN"},
			},
			payment: wallet.Money{Amount: "19.02", Currency: "PLN"},
			want: wallet.Reversal{
				Provider: wallet.Xsolla, Intent: "xs_payment_77", At: now, Refunds: []wallet.Refund{{ID: "xs_partial_9_b", Cents: 200}},
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			kept := &store{order: paid, payment: wallet.Settlement{Transaction: 9, Payment: tc.payment}}
			s, _ := service(t, kept, &xsolla{notice: tc.notice})

			_, err := s.ReceiveXsolla(t.Context(), nil, "signed")

			require.NoError(t, err)
			assert.Equal(t, []wallet.Reversal{tc.want}, kept.reversals)
		})
	}
}

func TestARefundFindsAHealedOrderByItsID(t *testing.T) {
	healed := pending(wallet.Paysafecard)
	healed.State = wallet.Paid
	full := wallet.XsollaNotice{Kind: wallet.XsollaRefunded, Transaction: 9, Order: healed.ID}
	euro := wallet.XsollaNotice{
		Kind: wallet.XsollaPartialRefund, Transaction: 9, Order: healed.ID, RefundID: "xs_partial_9_c",
		Refunded: wallet.Money{Amount: "0.50", Currency: "EUR"},
	}
	zloty := euro
	zloty.Refunded = wallet.Money{Amount: "2.00", Currency: "PLN"}
	zloty.Paid = wallet.Money{Amount: "8.00", Currency: "PLN"}
	unstated := zloty
	unstated.Paid = wallet.Money{}
	whole := zloty
	whole.Paid = wallet.Money{Amount: "2.0", Currency: "PLN"}
	unnamed := full
	unnamed.Order = ""
	open, card, reversed := healed, healed, healed
	open.State, card.Method, reversed.State = wallet.Pending, wallet.Card, wallet.Reversed
	for name, tc := range map[string]struct {
		order   wallet.TopUp
		notice  wallet.XsollaNotice
		want    []wallet.Reversal
		refused error
	}{
		"full refund": {order: healed, notice: full, want: []wallet.Reversal{
			{Provider: wallet.Xsolla, Intent: "xs_payment_77", Cents: 200, At: now},
		}},
		"after a full refund": {order: reversed, notice: full, want: []wallet.Reversal{
			{Provider: wallet.Xsolla, Intent: "xs_payment_77", Cents: 200, At: now},
		}},
		"partial refund in euros": {order: healed, notice: euro, want: []wallet.Reversal{
			{Provider: wallet.Xsolla, Intent: "xs_payment_77", At: now, Refunds: []wallet.Refund{{ID: "xs_partial_9_c", Cents: 50}}},
		}},
		"partial refund in another currency, a share of what it states was paid": {order: healed, notice: zloty, want: []wallet.Reversal{
			{Provider: wallet.Xsolla, Intent: "xs_payment_77", At: now, Refunds: []wallet.Refund{{ID: "xs_partial_9_c", Cents: 50}}},
		}},
		"partial refund in another currency, no payment stated": {order: healed, notice: unstated, refused: wallet.ErrUnsettled},
		"partial refund as large as the payment it states, a full reversal": {order: healed, notice: whole, want: []wallet.Reversal{
			{Provider: wallet.Xsolla, Intent: "xs_payment_77", At: now, Refunds: []wallet.Refund{{ID: "xs_partial_9_c", Cents: 200}}},
		}},
		"no order named":     {order: healed, notice: unnamed, refused: wallet.ErrUnpaid},
		"order not paid yet": {order: open, notice: full, refused: wallet.ErrUnpaid},
		"card order":         {order: card, notice: full, refused: wallet.ErrUnpaid},
	} {
		t.Run(name, func(t *testing.T) {
			kept := &store{order: tc.order}
			s, _ := service(t, kept, &xsolla{notice: tc.notice})

			_, err := s.ReceiveXsolla(t.Context(), nil, "signed")

			if tc.refused != nil {
				assert.ErrorIs(t, err, tc.refused)
				assert.Empty(t, kept.reversals)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, kept.reversals)
		})
	}
}

func TestAPartialRefundInAnotherCurrencyIsRefused(t *testing.T) {
	paid := pending(wallet.Paysafecard)
	paid.State = wallet.Paid
	kept := &store{order: paid, payment: wallet.Settlement{Transaction: 9, Payment: wallet.Money{Amount: "2.49", Currency: "USD"}}}
	s, _ := service(t, kept, &xsolla{notice: wallet.XsollaNotice{
		Kind: wallet.XsollaPartialRefund, Transaction: 9, RefundID: "x", Refunded: wallet.Money{Amount: "1", Currency: "GBP"},
	}})

	_, err := s.ReceiveXsolla(t.Context(), nil, "signed")

	assert.ErrorIs(t, err, wallet.ErrMismatch)
	assert.ErrorIs(t, err, wallet.ErrUnsettled)
	assert.Empty(t, kept.reversals)
}

func TestShareRoundsUpSoRefundsThatAddUpToThePaymentReverseItAll(t *testing.T) {
	for _, tc := range []struct {
		part, whole string
		cents, want uint32
	}{
		{"2.49", "2.49", 200, 200},
		{"1.245", "2.49", 200, 100},
		{"0.01", "2.49", 200, 1},
		{"0.001", "2.49", 200, 1},
		{"6.34", "19.02", 400, 134},
		{"117.48", "117.48", 200, 200},
		{"39.16", "117.48", 200, 67},
	} {
		got, err := wallet.Share(wallet.Money{Amount: tc.part, Currency: "X"}, wallet.Money{Amount: tc.whole, Currency: "X"}, tc.cents)
		require.NoError(t, err)
		assert.Equal(t, tc.want, got, "%s of %s", tc.part, tc.whole)
	}
	for _, part := range []string{"2.50", "-1", "0", "1.23456", "", "1e2"} {
		_, err := wallet.Share(wallet.Money{Amount: part, Currency: "X"}, wallet.Money{Amount: "2.49", Currency: "X"}, 200)
		assert.ErrorIs(t, err, wallet.ErrMismatch, part)
	}
}

func TestARefusedOrderClosesAtItsFirstSearch(t *testing.T) {
	kept := &store{order: pending(wallet.Paysafecard)}
	gateway := &xsolla{searchErr: wallet.ErrMismatch}
	s, _ := service(t, kept, gateway)

	_, err := s.Order(t.Context(), kept.order.Buyer, kept.order.ID)

	assert.ErrorIs(t, err, wallet.ErrUnsettled)
	assert.ErrorIs(t, err, wallet.ErrMismatch)
	assert.Equal(t, []wallet.Result{{State: wallet.Expired}}, kept.applied)
}

func TestAReturningBuyerHealsAMissedPaidNotice(t *testing.T) {
	kept := &store{order: pending(wallet.Paysafecard)}
	gateway := &xsolla{result: wallet.Result{State: wallet.Paid, Intent: "xs_payment_77"}}
	s, _ := service(t, kept, gateway)

	_, err := s.Order(t.Context(), kept.order.Buyer, kept.order.ID)

	require.NoError(t, err)
	assert.Equal(t, []wallet.Result{{State: wallet.Paid, Intent: "xs_payment_77", PaidAt: now, VerifiedAt: now}}, kept.applied)
}

func TestAnUnpaidVoucherOrderClosesAfterADay(t *testing.T) {
	kept := &store{order: pending(wallet.Paysafecard)}
	s, clock := service(t, kept, &xsolla{result: wallet.Result{State: wallet.Pending}})

	_, err := s.Order(t.Context(), kept.order.Buyer, kept.order.ID)
	require.NoError(t, err)
	assert.Empty(t, kept.applied)

	clock.Advance(26 * time.Hour)
	_, err = s.Order(t.Context(), kept.order.Buyer, kept.order.ID)
	require.NoError(t, err)
	assert.Equal(t, []wallet.Result{{State: wallet.Expired}}, kept.applied)
}

func TestALateNoticeStillCreditsAClosedVoucherOrder(t *testing.T) {
	order := pending(wallet.Paysafecard)
	order.State = wallet.Expired
	assert.True(t, order.PayableLate(wallet.Paid))
	order.Method = wallet.Card
	assert.False(t, order.PayableLate(wallet.Paid))
}

type slow struct{ xsolla }

func (*slow) TopUpResult(ctx context.Context, _ wallet.TopUp) (wallet.Result, error) {
	<-ctx.Done()
	return wallet.Result{}, fmt.Errorf("search Xsolla: %w", ctx.Err())
}

type stripe struct{ checked []wallet.ID }

func (*stripe) OpenTopUp(context.Context, wallet.TopUp) (checkouts.Page, error) {
	return checkouts.Page{}, nil
}

func (g *stripe) TopUpResult(_ context.Context, o wallet.TopUp) (wallet.Result, error) {
	g.checked = append(g.checked, o.ID)
	return wallet.Result{State: wallet.Pending}, nil
}

type due struct {
	store
	orders map[wallet.ID]wallet.TopUp
	work   []wallet.Work
}

func (s *due) Due(context.Context, time.Time) ([]wallet.Work, error) { return s.work, nil }

func (s *due) Order(_ context.Context, id wallet.ID) (wallet.TopUp, error) { return s.orders[id], nil }

func TestRecoveryNeverMakesCardOrdersWaitForASlowXsolla(t *testing.T) {
	voucher := pending(wallet.Paysafecard)
	card := pending(wallet.Card)
	card.Session = "cs_test_1"
	kept := &due{
		orders: map[wallet.ID]wallet.TopUp{voucher.ID: voucher, card.ID: card},
		work:   []wallet.Work{{ID: voucher.ID, Buyer: voucher.Buyer, Xsolla: true}, {ID: card.ID, Buyer: card.Buyer}},
	}
	cards := &stripe{}
	s := wallet.New(cptime.NewFixedClock(now), cosmetics.Catalog{}, kept, cards, nil).InMode(false).
		WithXsolla(&slow{}, routes(t))
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()

	err := s.Recover(ctx)

	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Equal(t, []wallet.ID{card.ID}, cards.checked)
	assert.Less(t, time.Since(start), 5*time.Second)
}
