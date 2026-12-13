package stripe_gateway_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
)

// fakeStripe answers what the gateway asks, and keeps each request: never the real Stripe.
type fakeStripe struct {
	mu       sync.Mutex
	requests []request
	answer   string
	status   int
}

type request struct {
	method, path string
	form         url.Values
	query        url.Values
	header       http.Header
}

func (f *fakeStripe) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	form, _ := url.ParseQuery(string(body))
	f.mu.Lock()
	f.requests = append(f.requests, request{
		method: r.Method, path: r.URL.Path, form: form, query: r.URL.Query(), header: r.Header.Clone(),
	})
	answer, status := f.answer, f.status
	f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if status != 0 {
		w.WriteHeader(status)
	}
	_, _ = io.WriteString(w, answer)
}

func (f *fakeStripe) last() request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests[len(f.requests)-1]
}

func gateway(t *testing.T, answer string) (stripe_gateway.Gateway, *fakeStripe) {
	t.Helper()
	fake := &fakeStripe{answer: answer}
	return gatewayFor(t, fake), fake
}

func gatewayFor(t *testing.T, handler http.Handler) stripe_gateway.Gateway {
	t.Helper()
	return gatewayWithKey(t, handler, testKey)
}

func gatewayWithKey(t *testing.T, handler http.Handler, key string) stripe_gateway.Gateway {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := stripe.NewClient(key, stripe.WithBackends(stripe.NewBackendsWithConfig(&stripe.BackendConfig{
		URL: stripe.String(server.URL), HTTPClient: server.Client(), MaxNetworkRetries: stripe.Int64(0),
	})))
	back, err := url.Parse("https://clickplanet.lol/play")
	require.NoError(t, err)
	return stripe_gateway.New(client, back)
}

func order(t *testing.T, plan plans.Plan) orders.Order {
	t.Helper()
	return orderFrom(t, plan, "")
}

func orderFrom(t *testing.T, plan plans.Plan, source orders.Source) orders.Order {
	t.Helper()
	buyer, err := orders.ParseAccountID(account)
	require.NoError(t, err)
	target, err := orders.ParseTarget(submission, "")
	require.NoError(t, err)
	placed, err := orders.Place(buyer, plan, target, true, source, time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	return placed
}

var (
	week  = plans.Price{Plan: plans.Week, ID: "price_week", Amount: 400, Currency: "eur"}
	month = plans.Price{Plan: plans.Month, ID: "price_month", Amount: 1000, Currency: "eur"}
)

func fullPrice(price plans.Price) plans.Offer {
	return plans.Offer{Price: price, Coupons: []plans.CouponID{}}
}

func TestAWeekIsSoldOnStripesPageUnderManagedPayments(t *testing.T) {
	gate, fake := gateway(t, `{"id":"cs_1","object":"checkout.session","url":"https://checkout.stripe.com/c/pay/cs_1"}`)

	placed := order(t, plans.Week)
	page, err := gate.Checkout(t.Context(), placed, fullPrice(week))
	require.NoError(t, err)

	assert.Equal(t, checkouts.Page{Session: "cs_1", URL: "https://checkout.stripe.com/c/pay/cs_1"}, page)
	sent := fake.last()
	assert.Equal(t, http.MethodPost, sent.method)
	assert.Equal(t, "/v1/checkout/sessions", sent.path)
	ref := string(placed.Checkout())
	require.NotEmpty(t, orders.ParseCheckoutID(ref))
	assert.Equal(t, "flag-"+ref, sent.header.Get("Idempotency-Key"))
	for key, value := range map[string]string{
		"metadata[checkout_id]":                      ref,
		"payment_intent_data[metadata][checkout_id]": ref,
		"mode":                                      "payment",
		"managed_payments[enabled]":                 "true",
		"line_items[0][price]":                      "price_week",
		"line_items[0][quantity]":                   "1",
		"client_reference_id":                       account,
		"metadata[account_id]":                      account,
		"metadata[submission_id]":                   submission,
		"metadata[plan]":                            "week",
		"metadata[starts_now_agreed_at]":            "2026-11-24T09:00:00Z",
		"payment_intent_data[metadata][account_id]": account,
		"success_url":                               "https://clickplanet.lol/play?checkout=" + ref + "&shop=paid",
		"cancel_url":                                "https://clickplanet.lol/play?checkout=" + ref + "&shop=cancelled",
	} {
		assert.Equal(t, value, sent.form.Get(key), key)
	}
	assert.False(t, sent.form.Has("subscription_data[metadata][plan]"))
	assert.False(t, sent.form.Has("discounts[0][coupon]"), "no sale runs")
	assert.False(t, sent.form.Has("metadata[source]"), "no source, none told")
}

// Each payment Stripe tells names its order's metadata: the session's and the payment's for a week, the
// subscription's for each invoice of a month or a year.
func TestTheSourceGoesToStripeBesideTheOrder(t *testing.T) {
	const mail = "mail:e1856fcf-a624-4763-b17c-ee36620bafc7"
	gate, fake := gateway(t, `{"id":"cs_1","object":"checkout.session","url":"https://checkout.stripe.com/c/pay/cs_1"}`)

	_, err := gate.Checkout(t.Context(), orderFrom(t, plans.Week, mail), fullPrice(week))
	require.NoError(t, err)
	assert.Equal(t, mail, fake.last().form.Get("metadata[source]"))
	assert.Equal(t, mail, fake.last().form.Get("payment_intent_data[metadata][source]"))

	_, err = gate.Checkout(t.Context(), orderFrom(t, plans.Month, mail), fullPrice(month))
	require.NoError(t, err)
	assert.Equal(t, mail, fake.last().form.Get("metadata[source]"))
	assert.Equal(t, mail, fake.last().form.Get("subscription_data[metadata][source]"))
}

func TestAMonthIsSoldAsASubscriptionThatCarriesItsOrder(t *testing.T) {
	gate, fake := gateway(t, `{"id":"cs_1","object":"checkout.session","url":"https://checkout.stripe.com/c/pay/cs_1"}`)

	_, err := gate.Checkout(t.Context(), order(t, plans.Month), fullPrice(month))
	require.NoError(t, err)

	sent := fake.last()
	assert.Equal(t, "subscription", sent.form.Get("mode"))
	ref := sent.form.Get("subscription_data[metadata][checkout_id]")
	require.NotEmpty(t, orders.ParseCheckoutID(ref))
	assert.Equal(t, ref, sent.form.Get("metadata[checkout_id]"))
	assert.Contains(t, sent.form.Get("success_url"), "checkout="+ref)
	assert.Equal(t, "true", sent.form.Get("managed_payments[enabled]"))
	assert.Equal(t, "month", sent.form.Get("subscription_data[metadata][plan]"))
	assert.Equal(t, submission, sent.form.Get("subscription_data[metadata][submission_id]"))
	assert.False(t, sent.form.Has("payment_intent_data[metadata][plan]"))
	assert.False(t, sent.form.Has("discounts[0][coupon]"), "no sale runs")
}

func TestASalesCouponIsTakenOffAWeeksPayment(t *testing.T) {
	gate, fake := gateway(t, `{"id":"cs_1","object":"checkout.session","url":"https://checkout.stripe.com/c/pay/cs_1"}`)

	_, err := gate.Checkout(t.Context(), order(t, plans.Week),
		plans.Offer{Price: week, Coupons: []plans.CouponID{"BLACKFRIDAY2026"}})
	require.NoError(t, err)

	sent := fake.last()
	assert.Equal(t, "payment", sent.form.Get("mode"))
	assert.Equal(t, "price_week", sent.form.Get("line_items[0][price]"), "the plan's own price, the coupon off it")
	assert.Equal(t, "BLACKFRIDAY2026", sent.form.Get("discounts[0][coupon]"))
	assert.Equal(t, "true", sent.form.Get("managed_payments[enabled]"))
}

func TestASalesCouponIsTakenOffAMonthsFirstInvoice(t *testing.T) {
	gate, fake := gateway(t, `{"id":"cs_1","object":"checkout.session","url":"https://checkout.stripe.com/c/pay/cs_1"}`)

	_, err := gate.Checkout(t.Context(), order(t, plans.Month),
		plans.Offer{Price: month, Coupons: []plans.CouponID{"BLACKFRIDAY2026"}})
	require.NoError(t, err)

	sent := fake.last()
	assert.Equal(t, "subscription", sent.form.Get("mode"))
	ref := sent.form.Get("subscription_data[metadata][checkout_id]")
	require.NotEmpty(t, orders.ParseCheckoutID(ref))
	assert.Equal(t, ref, sent.form.Get("metadata[checkout_id]"))
	assert.Contains(t, sent.form.Get("success_url"), "checkout="+ref)
	assert.Equal(t, "BLACKFRIDAY2026", sent.form.Get("discounts[0][coupon]"))
	assert.False(t, sent.form.Has("subscription_data[coupon]"), "the coupon's duration says which invoices it takes")
}

func TestARenewalStopsAtTheEndOfItsPeriod(t *testing.T) {
	gate, fake := gateway(t, `{"id":"sub_1","object":"subscription","cancel_at_period_end":true}`)

	require.NoError(t, gate.StopAtPeriodEnd(t.Context(), "sub_1"))

	sent := fake.last()
	assert.Equal(t, "/v1/subscriptions/sub_1", sent.path)
	assert.Equal(t, "true", sent.form.Get("cancel_at_period_end"))
}

func TestAnInvoicesIntentIsReadFromItsPayments(t *testing.T) {
	gate, fake := gateway(t, `{"object":"list","has_more":false,"url":"/v1/invoice_payments","data":[
		{"id":"inpay_1","object":"invoice_payment","invoice":"in_1","status":"paid",
		 "payment":{"type":"payment_intent","payment_intent":"pi_9"}}]}`)

	intent, err := gate.IntentOf(t.Context(), "in_1")
	require.NoError(t, err)

	assert.Equal(t, payments.IntentID("pi_9"), intent)
	sent := fake.last()
	assert.Equal(t, "/v1/invoice_payments", sent.path)
	assert.Equal(t, "in_1", sent.query.Get("invoice"))
	assert.Equal(t, "paid", sent.query.Get("status"))
}

func TestAnInvoiceWithNoPaidIntentIsAnError(t *testing.T) {
	gate, _ := gateway(t, `{"object":"list","has_more":false,"url":"/v1/invoice_payments","data":[]}`)

	_, err := gate.IntentOf(t.Context(), "in_1")

	require.ErrorIs(t, err, stripe_gateway.ErrNoIntent)
}

func TestARefundGivesAPaymentsMoneyBackOnce(t *testing.T) {
	gate, fake := gateway(t, `{"id":"re_1","object":"refund","payment_intent":"pi_1","status":"succeeded"}`)

	require.NoError(t, gate.Refund(t.Context(), "pi_1"))

	sent := fake.last()
	assert.Equal(t, http.MethodPost, sent.method)
	assert.Equal(t, "/v1/refunds", sent.path)
	assert.Equal(t, "pi_1", sent.form.Get("payment_intent"))
	assert.Empty(t, sent.form.Get("amount"), "in full")
	assert.Equal(t, "refund-pi_1", sent.header.Get("Idempotency-Key"), "told twice, refunded once")
}

func TestAPaymentRefundedAlreadyIsNoError(t *testing.T) {
	gate, fake := gateway(t, `{"error":{"type":"invalid_request_error","code":"charge_already_refunded",
		"message":"Charge ch_1 has already been refunded."}}`)
	fake.status = http.StatusBadRequest

	require.NoError(t, gate.Refund(t.Context(), "pi_1"))
}

func TestAFailedRefundIsAnError(t *testing.T) {
	gate, fake := gateway(t, `{"error":{"type":"api_error","message":"Try again."}}`)
	fake.status = http.StatusInternalServerError

	require.Error(t, gate.Refund(t.Context(), "pi_1"))
}

func TestASubscriptionIsCancelledNow(t *testing.T) {
	gate, fake := gateway(t, `{"id":"sub_1","object":"subscription","status":"canceled"}`)

	require.NoError(t, gate.Cancel(t.Context(), "sub_1"))

	sent := fake.last()
	assert.Equal(t, http.MethodDelete, sent.method)
	assert.Equal(t, "/v1/subscriptions/sub_1", sent.path)
}

func TestASubscriptionCancelledAlreadyIsNoError(t *testing.T) {
	gate, fake := gateway(t, `{"error":{"type":"invalid_request_error","code":"resource_missing",
		"message":"No such subscription: 'sub_1'"}}`)
	fake.status = http.StatusNotFound

	require.NoError(t, gate.Cancel(t.Context(), "sub_1"))
}

func TestAPageIsClosedBeforeItIsPaid(t *testing.T) {
	gate, fake := gateway(t, `{"id":"cs_1","object":"checkout.session","status":"expired"}`)

	require.NoError(t, gate.Expire(t.Context(), "cs_1"))

	sent := fake.last()
	assert.Equal(t, http.MethodPost, sent.method)
	assert.Equal(t, "/v1/checkout/sessions/cs_1/expire", sent.path)
}

func TestAPageNoLongerOpenIsNoError(t *testing.T) {
	gate, fake := gateway(t, `{"error":{"type":"invalid_request_error","message":"Only Checkout Sessions with a `+
		`status in [\"open\"] can be expired. This Checkout Session has a status of `+"`complete`"+`."}}`)
	fake.status = http.StatusBadRequest

	require.NoError(t, gate.Expire(t.Context(), "cs_1"), "paid or expired: nothing left to close")
}

func TestOnlyAnOpenUnpaidMatchingSessionCanBeResumed(t *testing.T) {
	attempt := checkouts.Reserved(order(t, plans.Week), fullPrice(week))
	attempt.Session = "cs_this"
	const page = "https://checkout.stripe.com/c/pay/cs_this"
	for _, tc := range []struct {
		state   string
		payment string
		want    checkouts.Live
	}{
		{"open", "unpaid", checkouts.Live{URL: page}},
		{"complete", "unpaid", checkouts.Live{}},
		{"complete", "paid", checkouts.Live{}},
		{"expired", "unpaid", checkouts.Live{Expired: true}},
		{"expired", "paid", checkouts.Live{}},
		{"expired", "no_payment_required", checkouts.Live{}},
		{"expired", "", checkouts.Live{}},
		{"", "unpaid", checkouts.Live{}},
	} {
		answer, err := json.Marshal(map[string]any{
			"id": attempt.Session.String(), "metadata": attempt.Order.Metadata(), "status": tc.state, "payment_status": tc.payment, "url": page,
		})
		require.NoError(t, err)
		gate, fake := gateway(t, string(answer))
		live, err := gate.Inspect(t.Context(), attempt)
		require.NoError(t, err)
		assert.Equal(t, tc.want, live)
		assert.Equal(t, "/v1/checkout/sessions/cs_this", fake.last().path)
		assert.Equal(t, http.MethodGet, fake.last().method)
		closed, err := gate.CloseUnpaid(t.Context(), attempt)
		require.NoError(t, err)
		assert.Equal(t, tc.want.Expired, closed)
		assert.Equal(t, "/v1/checkout/sessions/cs_this/expire", fake.last().path)
	}
	gate, _ := gateway(t, `{"id":"cs_this","status":"open","payment_status":"unpaid","url":"https://checkout.stripe.com/c/pay/cs_this"}`)
	_, err := gate.Inspect(t.Context(), attempt)
	require.Error(t, err, "no matching metadata")
}

func TestExpiryRequiresTheSameBuyerAndNoSubscriptionInProgress(t *testing.T) {
	a := checkouts.Reserved(order(t, plans.Month), fullPrice(month))
	a.Session = "cs_this"
	for _, field := range []string{"client_reference_id", "subscription"} {
		session := map[string]any{
			"id": a.Session.String(), "metadata": a.Order.Metadata(), "mode": "subscription",
			"status": "expired", "payment_status": "unpaid", field: "another",
		}
		answer, err := json.Marshal(session)
		require.NoError(t, err)
		gate, _ := gateway(t, string(answer))
		live, err := gate.Inspect(t.Context(), a)
		if field == "client_reference_id" {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
		}
		assert.Empty(t, live)
	}
}

func TestAnExpiredPageCannotReleaseMoneyStillInFlight(t *testing.T) {
	attempt := checkouts.Reserved(order(t, plans.Week), fullPrice(week))
	attempt.Session = "cs_this"
	for _, tc := range []struct {
		intent  any
		expired bool
	}{
		{"pi_this", false},
		{map[string]any{"id": "pi_this", "status": "processing"}, false},
		{map[string]any{"id": "pi_this", "status": "succeeded"}, false},
		{map[string]any{"id": "pi_this", "status": "requires_capture"}, false},
		{map[string]any{"id": "pi_this", "status": "canceled", "amount_received": 1}, false},
		{map[string]any{"id": "pi_this", "status": "canceled"}, true},
		{map[string]any{"id": "pi_this", "status": "requires_payment_method"}, true},
	} {
		answer, err := json.Marshal(map[string]any{
			"id": attempt.Session.String(), "metadata": attempt.Order.Metadata(), "status": "expired",
			"payment_status": "unpaid", "payment_intent": tc.intent,
		})
		require.NoError(t, err)
		gate, fake := gateway(t, string(answer))
		live, err := gate.Inspect(t.Context(), attempt)
		require.NoError(t, err)
		assert.Equal(t, checkouts.Live{Expired: tc.expired}, live, "%v", tc.intent)
		assert.Contains(t, fake.last().query.Encode(), "payment_intent")
		closed, err := gate.CloseUnpaid(t.Context(), attempt)
		require.NoError(t, err)
		assert.Equal(t, tc.expired, closed, "%v", tc.intent)
		assert.Contains(t, fake.last().form.Encode(), "payment_intent")
	}
}
