package stripe_gateway_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
)

func cosmeticOrder(t *testing.T) cosmetics.Order {
	t.Helper()
	buyer, err := orders.ParseAccountID(account)
	require.NoError(t, err)
	return cosmetics.Order{
		ID: "00000000-0000-4000-8000-000000000001", Session: "cs_test", Buyer: buyer,
		Offer:  cosmetics.Offer{ProductID: "nameplate.aurora", PriceID: "price_test", Amount: 299, Currency: "eur"},
		Source: "shop", AgreedAt: time.Now().UTC().Truncate(time.Second),
	}
}

const openSession = `{
 "id":"cs_test","livemode":false,"mode":"payment","status":"open","payment_status":"unpaid","url":"https://checkout.invalid/page",
 "managed_payments":{"enabled":true},"amount_total":299,"currency":"eur",
 "client_reference_id":"00000000-0000-0000-0000-00000000000a",
 "metadata":{"account_id":"00000000-0000-0000-0000-00000000000a","product_id":"nameplate.aurora",
  "cosmetic_order_id":"00000000-0000-4000-8000-000000000001"},
 "line_items":{"data":[{"price":{"id":"price_test","livemode":false},"quantity":1,"amount_total":299,"currency":"eur"}]}}
`

func TestCosmeticCheckoutUsesTheSnapshotAndSameStripeKeyForEveryRetry(t *testing.T) {
	g, fake := gateway(t, openSession)
	o := cosmeticOrder(t)
	for range 2 {
		page, err := g.OpenCosmetic(t.Context(), o)
		require.NoError(t, err)
		assert.Equal(t, o.Session, page.Session)
		req := fake.last()
		assert.Equal(t, http.MethodPost, req.method)
		assert.Equal(t, "/v1/checkout/sessions", req.path)
		assert.Equal(t, "cosmetic-"+string(o.ID), req.header.Get("Idempotency-Key"))
		for key, want := range map[string]string{
			"mode": "payment", "managed_payments[enabled]": "true",
			"line_items[0][price]": "price_test", "line_items[0][quantity]": "1", "client_reference_id": account,
			"metadata[cosmetic_order_id]": string(o.ID), "payment_intent_data[metadata][cosmetic_order_id]": string(o.ID),
			"metadata[source]": "shop", "metadata[starts_now_agreed_at]": o.AgreedAt.Format(time.RFC3339),
			"success_url": "https://clickplanet.lol/play?cosmeticOrder=" + string(o.ID) + "&shop=paid",
			"cancel_url":  "https://clickplanet.lol/play?cosmeticOrder=" + string(o.ID) + "&shop=cancelled",
			"expires_at":  strconv.FormatInt(o.ExpiresAt().Unix(), 10),
		} {
			assert.Equal(t, want, req.form.Get(key), key)
		}
		assert.False(t, req.form.Has("metadata[plan]"))
		assert.False(t, req.form.Has("adaptive_pricing[enabled]"), "Managed Payments controls Adaptive Pricing")
	}
}

func paidSession(t *testing.T) string {
	t.Helper()
	var session map[string]any
	require.NoError(t, json.Unmarshal([]byte(openSession), &session))
	session["status"] = "complete"
	session["payment_status"] = "paid"
	session["invoice"] = "in_test"
	session["payment_intent"] = map[string]any{
		"id": "pi_test", "livemode": false, "amount": 299, "amount_received": 299,
		"currency": "eur", "status": "succeeded", "created": 1796083100,
	}
	data, err := json.Marshal(session)
	require.NoError(t, err)
	return string(data)
}

const cosmeticPayment = `{"object":"list","has_more":false,"data":[{
 "id":"inpay_test","status":"paid","livemode":false,"invoice":"in_test","amount_paid":299,"currency":"eur",
 "payment":{"type":"payment_intent","payment_intent":"pi_test"},"created":1796083150,
 "status_transitions":{"paid_at":1796083199}}]}`

func cosmeticGateway(t *testing.T, session, invoice string) (stripe_gateway.Gateway, *fakeStripe, *fakeStripe) {
	t.Helper()
	checkout, payments := &fakeStripe{answer: session}, &fakeStripe{answer: invoice}
	mux := http.NewServeMux()
	mux.Handle("GET /v1/checkout/sessions/cs_test", checkout)
	mux.Handle("GET /v1/invoice_payments", payments)
	return gatewayFor(t, mux), checkout, payments
}

func TestCosmeticFulfillmentRequiresOneMatchingPaidStripeLineAndSucceededIntent(t *testing.T) {
	o := cosmeticOrder(t)
	paid := paidSession(t)
	g, fake, payments := cosmeticGateway(t, paid, cosmeticPayment)
	result, err := g.CosmeticResult(t.Context(), o)
	require.NoError(t, err)
	assert.Equal(t, cosmetics.Result{State: cosmetics.Paid, Intent: "pi_test", PaidAt: time.Unix(1796083199, 0).UTC(), LiveMode: stripe.Bool(false)}, result)
	req := fake.last()
	assert.Equal(t, http.MethodGet, req.method)
	assert.Equal(t, "/v1/checkout/sessions/cs_test", req.path)
	assert.Contains(t, req.query.Encode(), "line_items")
	assert.Contains(t, req.query.Encode(), "payment_intent")
	query := payments.last().query
	assert.Equal(t, "payment_intent", query.Get("payment[type]"))
	assert.Equal(t, "pi_test", query.Get("payment[payment_intent]"))
	assert.Equal(t, "paid", query.Get("status"))
	for _, change := range [][2]string{
		{"price_test", "price_wrong"},
		{`"amount_total":299`, `"amount_total":1`},
		{`"currency":"eur"`, `"currency":"usd"`},
		{`"quantity":1`, `"quantity":2`},
		{`"amount_received":299`, `"amount_received":0`},
		{"succeeded", "processing"},
		{"cs_test", "cs_unknown"},
		{string(o.ID), submission},
		{account, submission},
		{"nameplate.aurora", "frame.orbit"},
		{`"enabled":true`, `"enabled":false`},
		{`"livemode":false`, `"livemode":true`},
		{`"payment_status":"paid"`, `"payment_status":"no_payment_required"`},
		{`"data":[`, `"has_more":true,"data":[`},
		{"payment_intent", "missing"},
	} {
		damaged := strings.ReplaceAll(paid, change[0], change[1])
		require.NotEqual(t, paid, damaged)
		g, _, _ := cosmeticGateway(t, damaged, cosmeticPayment)
		_, err := g.CosmeticResult(t.Context(), o)
		require.ErrorIs(t, err, cosmetics.ErrMismatch, change[0])
	}
}

func TestCosmeticPaymentUsesTheCatalogPriceWhenStripeShowsLocalCurrency(t *testing.T) {
	var session map[string]any
	require.NoError(t, json.Unmarshal([]byte(paidSession(t)), &session))
	intent, ok := session["payment_intent"].(map[string]any)
	require.True(t, ok)
	local := map[string]any{"presentment_amount": 1299, "presentment_currency": "pln"}
	session["presentment_details"], intent["presentment_details"] = local, local
	body, err := json.Marshal(session)
	require.NoError(t, err)

	o := cosmeticOrder(t)
	g, _, _ := cosmeticGateway(t, string(body), cosmeticPayment)
	result, err := g.CosmeticResult(t.Context(), o)
	require.NoError(t, err)
	assert.Equal(t, cosmetics.Paid, result.State)

	o.Offer.Amount, o.Offer.Currency = 1299, "pln"
	_, err = g.CosmeticResult(t.Context(), o)
	require.ErrorIs(t, err, cosmetics.ErrMismatch)
}

func TestCosmeticPaymentTimeRequiresTheExactPaidInvoicePayment(t *testing.T) {
	o := cosmeticOrder(t)
	paid := paidSession(t)
	for _, change := range [][2]string{
		{"in_test", "in_other"},
		{"pi_test", "pi_other"},
		{`"type":"payment_intent"`, `"type":"charge"`},
		{`"status":"paid"`, `"status":"open"`},
		{`"livemode":false`, `"livemode":true`},
		{`"livemode":false`, `"livemode":null`},
		{`"livemode":false,`, ""},
		{`"amount_paid":299`, `"amount_paid":1`},
		{"eur", "usd"},
		{"status_transitions", "missing"},
		{"1796083199", "0"},
		{`"has_more":false`, `"has_more":true`},
		{`"data":[`, `"data":[{"id":"inpay_other"},`},
		{"data", "missing"},
	} {
		damaged := strings.ReplaceAll(cosmeticPayment, change[0], change[1])
		require.NotEqual(t, cosmeticPayment, damaged)
		g, _, _ := cosmeticGateway(t, paid, damaged)
		_, err := g.CosmeticResult(t.Context(), o)
		require.ErrorIs(t, err, cosmetics.ErrMismatch, change[0])
	}
}

func TestCosmeticPaymentWaitsForStripeAndCanFailOrExpire(t *testing.T) {
	o := cosmeticOrder(t)
	delayed := strings.NewReplacer(`"payment_status":"paid"`, `"payment_status":"unpaid"`, "succeeded", "processing",
		`"amount_received":299`, `"amount_received":0`).Replace(paidSession(t))
	for _, test := range []struct {
		body  string
		state cosmetics.State
	}{
		{openSession, cosmetics.Pending},
		{strings.ReplaceAll(openSession, `"open"`, `"expired"`), cosmetics.Expired},
		{delayed, cosmetics.Processing},
		{strings.ReplaceAll(delayed, `"complete"`, `"expired"`), cosmetics.Processing},
		{strings.ReplaceAll(delayed, `"complete"`, `"open"`), cosmetics.Processing},
		{strings.ReplaceAll(delayed, "processing", "requires_payment_method"), cosmetics.Failed},
		{strings.ReplaceAll(delayed, "processing", "canceled"), cosmetics.Failed},
		{paidSession(t), cosmetics.Paid},
	} {
		g, _, _ := cosmeticGateway(t, test.body, cosmeticPayment)
		result, err := g.CosmeticResult(t.Context(), o)
		require.NoError(t, err)
		assert.Equal(t, test.state, result.State)
	}
}

func TestCosmeticExpiryNeedsTheSameUnpaidIntentWithNoPaymentInFlight(t *testing.T) {
	o := cosmeticOrder(t)
	o.Intent = "pi_test"
	expired := strings.NewReplacer(`"complete"`, `"expired"`, `"payment_status":"paid"`, `"payment_status":"unpaid"`,
		`"amount_received":299`, `"amount_received":0`, "succeeded", "canceled").Replace(paidSession(t))
	for _, status := range []string{"canceled", "requires_payment_method"} {
		g, _ := gateway(t, strings.ReplaceAll(expired, "canceled", status))
		result, err := g.CosmeticResult(t.Context(), o)
		require.NoError(t, err)
		assert.Equal(t, cosmetics.Result{State: cosmetics.Expired, Intent: o.Intent}, result)
	}
	for _, change := range [][2]string{
		{"pi_test", "pi_other"},
		{"payment_intent", "missing"},
		{`"amount":299`, `"amount":1`},
		{`"amount_received":0`, `"amount_received":299`},
		{`"id":"pi_test","livemode":false`, `"id":"pi_test","livemode":true`},
		{"canceled", "succeeded"},
		{"canceled", "requires_capture"},
		{"canceled", "requires_action"},
		{"canceled", "unknown"},
		{"canceled", ""},
	} {
		damaged := strings.ReplaceAll(expired, change[0], change[1])
		require.NotEqual(t, expired, damaged)
		g, _ := gateway(t, damaged)
		_, err := g.CosmeticResult(t.Context(), o)
		require.ErrorIs(t, err, cosmetics.ErrMismatch, change[0])
	}
}

func TestCosmeticEventsNeedASignatureAndDoNotCreateFlagPayments(t *testing.T) {
	o := cosmeticOrder(t)
	for _, kind := range []stripe.EventType{
		stripe.EventTypeCheckoutSessionCompleted, stripe.EventTypeCheckoutSessionExpired,
		stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded, stripe.EventTypeCheckoutSessionAsyncPaymentFailed,
	} {
		payload, signature := stripe_gateway.Signed("evt_test", kind, map[string]any{
			"id": o.Session, "livemode": false, "metadata": map[string]string{"cosmetic_order_id": string(o.ID)},
		}, time.Now())
		n := read(t, payload, signature)
		assert.Equal(t, notices.Cosmetic, n.Kind)
		assert.Equal(t, cosmetics.Notice{Order: o.ID, Session: o.Session}, n.Cosmetic)
		_, err := stripe_gateway.NewReader(stripe_gateway.TestSecret).Read(payload, "bad")
		require.ErrorIs(t, err, notices.ErrNotStripes)
	}
}

func TestCosmeticCheckoutRequiresTheSameExplicitModeThroughout(t *testing.T) {
	const testMode, liveMode = `"livemode":false`, `"livemode":true`
	live := func(body string) string { return strings.ReplaceAll(body, testMode, liveMode) }
	o := cosmeticOrder(t)
	o.LiveMode = true
	g, _ := gateway(t, live(openSession))
	_, err := g.OpenCosmetic(t.Context(), o)
	require.ErrorIs(t, err, cosmetics.ErrMismatch, "test gateway and live order")
	_, err = g.WithCosmeticMode(true).OpenCosmetic(t.Context(), o)
	require.NoError(t, err)
	g, _ = gateway(t, openSession)
	_, err = g.WithCosmeticMode(true).OpenCosmetic(t.Context(), o)
	require.ErrorIs(t, err, cosmetics.ErrMismatch, "test session and live order")

	paid, invoice := live(paidSession(t)), live(cosmeticPayment)
	g, _, _ = cosmeticGateway(t, paid, invoice)
	result, err := g.WithCosmeticMode(true).CosmeticResult(t.Context(), o)
	require.NoError(t, err)
	require.Equal(t, cosmetics.Paid, result.State)
	assert.Equal(t, stripe.Bool(true), result.LiveMode)
	for _, tc := range []struct {
		name, session, receipt string
	}{
		{"missing session mode", strings.Replace(paid, liveMode+`,"managed_payments"`, `"managed_payments"`, 1), invoice},
		{"test session", strings.Replace(paid, liveMode+`,"managed_payments"`, testMode+`,"managed_payments"`, 1), invoice},
		{"test price", strings.Replace(paid, `"price_test",`+liveMode, `"price_test",`+testMode, 1), invoice},
		{"test intent", strings.Replace(paid, `"pi_test",`+liveMode, `"pi_test",`+testMode, 1), invoice},
		{"test receipt", paid, cosmeticPayment},
		{"test receipt with outstanding session", openSession, cosmeticPayment},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _, _ := cosmeticGateway(t, tc.session, tc.receipt)
			_, err := g.WithCosmeticMode(true).CosmeticResult(t.Context(), o)
			require.ErrorIs(t, err, cosmetics.ErrMismatch)
		})
	}
	o.LiveMode = false
	for _, body := range []string{
		strings.Replace(openSession, testMode+`,`, "", 1),
		strings.Replace(openSession, `"price_test",`+testMode, `"price_test"`, 1),
		strings.Replace(paidSession(t), `"pi_test",`+testMode, `"pi_test"`, 1),
	} {
		g, _, _ := cosmeticGateway(t, body, cosmeticPayment)
		_, err := g.CosmeticResult(t.Context(), o)
		require.ErrorIs(t, err, cosmetics.ErrMismatch, "missing evidence is never sandbox evidence")
	}
}
