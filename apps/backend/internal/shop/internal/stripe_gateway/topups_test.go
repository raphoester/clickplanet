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
	"github.com/stripe/stripe-go/v87/webhook"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

const (
	topUpID = "00000000-0000-4000-8000-000000000022"
	testKey = "sk_test_fake"
)

func topUp(t *testing.T) wallet.TopUp {
	t.Helper()
	buyer, err := orders.ParseAccountID(account)
	require.NoError(t, err)
	return wallet.TopUp{
		ID: topUpID, Session: "cs_test", Buyer: buyer, Source: "shop",
		Quote:    wallet.Quote{Quantity: 250, Cents: 950},
		AgreedAt: time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC),
	}
}

const (
	topUpMeta = `{
 "account_id":"00000000-0000-0000-0000-00000000000a","shekel_order_id":"00000000-0000-4000-8000-000000000022",
 "shekels":"250","eur_cents":"950","starts_now_agreed_at":"2026-11-24T09:00:00Z","source":"shop"}`
	topUpSession = `{
 "id":"cs_test","livemode":false,"mode":"payment","allowed_payment_method_types":["card"],
 "client_reference_id":"00000000-0000-0000-0000-00000000000a","amount_total":950,"currency":"eur","metadata":` + topUpMeta + `,
 "line_items":{"has_more":false,"data":[{"quantity":1,"amount_total":950,"currency":"eur",
 "price":{"id":"price_test","livemode":false,"currency":"eur","type":"one_time","unit_amount":950}}]},`
	openTopUp   = topUpSession + `"status":"open","payment_status":"unpaid","url":"https://checkout.stripe.com/c/pay/cs_test"}`
	topUpIntent = `"payment_intent":{"id":"pi_top","livemode":false,"amount":950,"currency":"eur","created":1796083150,
 "capture_method":"automatic","amount_capturable":0,"metadata":` + topUpMeta
	topUpCharge = `{
 "id":"ch_top","livemode":false,"payment_intent":"pi_top","payment_method_details":{"type":"card"},
 "amount":950,"amount_captured":950,"currency":"eur","paid":true,"captured":true,"created":1796083199,
 "status":"succeeded","refunded":false,"amount_refunded":0,"disputed":false}`
	paidTopUp = topUpSession + `"status":"complete","payment_status":"paid",` + topUpIntent +
		`,"status":"succeeded","amount_received":950,"latest_charge":` + topUpCharge + `}}`
)

func TestShekelCheckoutIsOneCardPaymentForTheStoredEuroQuote(t *testing.T) {
	g, fake := gateway(t, openTopUp)
	o := topUp(t)
	for _, key := range []string{"", "sk_live_fake", "rk_live_fake", "sk_test_other"} {
		_, err := g.WithTopUps(key, false).OpenTopUp(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrUnavailable)
		_, err = g.WithTopUps(key, false).TopUpResult(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrUnavailable)
	}
	require.Empty(t, fake.requests)
	for range 2 {
		page, err := g.WithTopUps(testKey, false).OpenTopUp(t.Context(), o)
		require.NoError(t, err)
		assert.Equal(t, o.Session, page.Session)
		req := fake.last()
		assert.Equal(t, http.MethodPost, req.method)
		assert.Equal(t, "/v1/checkout/sessions", req.path)
		assert.Equal(t, "shekels-"+topUpID, req.header.Get("Idempotency-Key"))
		for k, want := range map[string]string{
			"mode": "payment", "adaptive_pricing[enabled]": "false", "allowed_payment_method_types[0]": "card",
			"payment_intent_data[capture_method]": "automatic", "client_reference_id": account,
			"line_items[0][price_data][product_data][name]": "250 ClickPlanet Shekels",
			"line_items[0][price_data][unit_amount]":        "950", "line_items[0][price_data][currency]": "eur",
			"line_items[0][quantity]": "1", "expires_at": strconv.FormatInt(o.ExpiresAt().Unix(), 10),
			"success_url": "https://clickplanet.lol/play?shekels=paid&order=" + topUpID,
			"cancel_url":  "https://clickplanet.lol/play?shekels=cancelled&order=" + topUpID,
		} {
			assert.Equal(t, want, req.form.Get(k), k)
		}
		var expected map[string]string
		require.NoError(t, json.Unmarshal([]byte(topUpMeta), &expected))
		for k, v := range expected {
			assert.Equal(t, v, req.form.Get("metadata["+k+"]"), k)
			assert.Equal(t, v, req.form.Get("payment_intent_data[metadata]["+k+"]"), k)
		}
		assert.Equal(t, "false", req.form.Get("managed_payments[enabled]"))
		assert.False(t, req.form.Has("line_items[0][price]"))
		assert.False(t, req.form.Has("metadata[plan]"))
	}
}

func TestShekelsRequireTheBoundSessionOneMatchingLineAndCapturedTestCardCharge(t *testing.T) {
	o := topUp(t)
	g, fake := gateway(t, paidTopUp)
	result, err := g.WithTopUps(testKey, false).TopUpResult(t.Context(), o)
	require.NoError(t, err)
	require.Equal(t, wallet.Result{State: wallet.Paid, Intent: "pi_top", PaidAt: time.Unix(1796083199, 0).UTC(), LiveMode: stripe.Bool(false)}, result)
	req := fake.last()
	assert.Equal(t, http.MethodGet, req.method)
	assert.Equal(t, "/v1/checkout/sessions/cs_test", req.path)
	assert.Contains(t, req.query.Encode(), "payment_intent.latest_charge.refunds")
	assert.Contains(t, req.query.Encode(), "line_items")
	assert.NotContains(t, req.query.Encode(), "balance_transaction")
	for _, change := range [][2]string{
		{"cs_test", "cs_other"},
		{`"livemode":false`, `"livemode":true`},
		{`"price_test","livemode":false`, `"price_test","livemode":null`},
		{`"pi_top","livemode":false`, `"pi_top","livemode":null`},
		{`"ch_top","livemode":false`, `"ch_top","livemode":true`},
		{`"payment_intent":"pi_top"`, `"payment_intent":"pi_wrong"`},
		{topUpID, submission},
		{account, submission},
		{`"shekels":"250"`, `"shekels":"500"`},
		{`"eur_cents":"950"`, `"eur_cents":"940"`},
		{"09:00:00", "09:00:01"},
		{`"currency":"eur"`, `"currency":"usd"`},
		{`"allowed_payment_method_types"`, `"managed_payments":{"enabled":true},"allowed_payment_method_types"`},
		{`"type":"card"`, `"type":"sepa_debit"`},
		{"automatic", "manual"},
		{`"amount_total":950`, `"amount_total":951`},
		{`"unit_amount":950`, `"unit_amount":951`},
		{`"quantity":1`, `"quantity":2`},
		{`"has_more":false`, `"has_more":true`},
		{`"payment_status":"paid"`, `"payment_status":"unpaid"`},
		{`"amount_received":950`, `"amount_received":949`},
		{`"amount_capturable":0`, `"amount_capturable":null`},
		{`"amount_captured":950`, `"amount_captured":949`},
		{`"amount_refunded":0`, `"amount_refunded":950`},
		{`"amount_refunded":0`, `"amount_refunded":null`},
		{`"captured":true`, `"captured":false`},
		{"1796083199", "0"},
		{"latest_charge", "unknown"},
		{"succeeded", "processing"},
	} {
		damaged := strings.Replace(paidTopUp, change[0], change[1], 1)
		require.NotEqual(t, paidTopUp, damaged)
		g, _ := gateway(t, damaged)
		_, err := g.WithTopUps(testKey, false).TopUpResult(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrMismatch, change[0])
	}
	o.Intent = "pi_other"
	_, err = g.WithTopUps(testKey, false).TopUpResult(t.Context(), o)
	require.ErrorIs(t, err, wallet.ErrMismatch)
}

func TestAnUnpaidTopUpResumesOrExpiresOnlyAfterVerification(t *testing.T) {
	processing := topUpSession + `"status":"complete","payment_status":"unpaid",` + topUpIntent + `,"status":"processing","amount_received":0}}`
	for _, tc := range []struct {
		body  string
		state wallet.State
	}{
		{openTopUp, wallet.Pending},
		{strings.Replace(openTopUp, `"open"`, `"expired"`, 1), wallet.Expired},
		{processing, wallet.Processing},
		{strings.Replace(processing, "complete", "expired", 1), wallet.Processing},
		{strings.Replace(processing, "processing", "canceled", 1), wallet.Failed},
		{strings.Replace(processing, "processing", "requires_capture", 1), ""},
		{strings.Replace(processing, "processing", "requires_action", 1), ""},
		{strings.NewReplacer("processing", "canceled", "amount_received", "unknown").Replace(processing), ""},
	} {
		g, _ := gateway(t, tc.body)
		r, err := g.WithTopUps(testKey, false).TopUpResult(t.Context(), topUp(t))
		if tc.state == "" {
			require.ErrorIs(t, err, wallet.ErrMismatch)
			continue
		}
		require.NoError(t, err)
		assert.Equal(t, tc.state, r.State)
		assert.Equal(t, tc.state == wallet.Pending, r.URL != "")
	}
}

func TestTopUpRecoveryChecksRefundsAndDisputesBeforeCrediting(t *testing.T) {
	for _, cents := range []uint32{125, 950} {
		s := strings.Replace(paidTopUp, `"amount_refunded":0`, `"amount_refunded":`+strconv.FormatUint(uint64(cents), 10), 1)
		if cents == 950 {
			s = strings.Replace(s, `"refunded":false`, `"refunded":true`, 1)
		}
		mux := http.NewServeMux()
		mux.Handle("GET /v1/checkout/sessions/cs_test", &fakeStripe{answer: s})
		mux.Handle("GET /v1/refunds", &fakeStripe{answer: refundPage(false, refundEntry("re_top", "succeeded", cents))})
		g := gatewayFor(t, mux)
		r, err := g.WithTopUps(testKey, false).TopUpResult(t.Context(), topUp(t))
		require.NoError(t, err)
		assert.Equal(t, cents, r.RefundedCents)
	}
	const lost = `{"object":"list","has_more":false,"data":[{"id":"dp_test","livemode":false,"charge":"ch_top","payment_intent":"pi_top","status":"lost"}]}`
	for _, tc := range []struct {
		body              string
		disputed, invalid bool
	}{
		{lost, true, false},
		{strings.Replace(lost, "lost", "won", 1), false, false},
		{strings.Replace(lost, "lost", "unknown", 1), false, true},
		{strings.Replace(lost, "pi_top", "pi_other", 1), false, true},
		{strings.Replace(lost, `"livemode":false`, `"livemode":null`, 1), false, true},
		{strings.Replace(lost, `"has_more":false`, `"has_more":true`, 1), false, true},
	} {
		mux := http.NewServeMux()
		disputes := &fakeStripe{answer: tc.body}
		mux.Handle("GET /v1/checkout/sessions/cs_test", &fakeStripe{answer: strings.Replace(paidTopUp, `"disputed":false`, `"disputed":true`, 1)})
		mux.Handle("GET /v1/disputes", disputes)
		r, err := gatewayFor(t, mux).WithTopUps(testKey, false).TopUpResult(t.Context(), topUp(t))
		assert.Equal(t, "ch_top", disputes.last().query.Get("charge"))
		if tc.invalid {
			require.ErrorIs(t, err, wallet.ErrMismatch)
			continue
		}
		require.NoError(t, err)
		assert.Equal(t, tc.disputed, r.Disputed)
	}
}

func TestOnlyUnambiguousSignedTestSessionsCanTriggerTopUpVerification(t *testing.T) {
	reader := stripe_gateway.NewReader(stripe_gateway.TestSecret)
	for _, kind := range []stripe.EventType{
		stripe.EventTypeCheckoutSessionCompleted, stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded,
		stripe.EventTypeCheckoutSessionAsyncPaymentFailed, stripe.EventTypeCheckoutSessionExpired,
	} {
		meta := map[string]any{"shekel_order_id": topUpID}
		s := stripe_gateway.Session("cs_test", "pi_top", meta)
		s["livemode"] = false
		payload, sig := stripe_gateway.Signed("evt_test", kind, s, time.Now())
		n := read(t, payload, sig)
		assert.Equal(t, notices.TopUp, n.Kind)
		assert.Equal(t, wallet.Notice{Order: topUpID, Session: "cs_test"}, n.TopUp)
		_, err := reader.Read(payload, "invalid")
		require.ErrorIs(t, err, notices.ErrNotStripes)
		for _, key := range []string{"plan", "cosmetic_order_id", "checkout_id", "product_id"} {
			meta[key] = submission
			payload, sig = stripe_gateway.Signed("evt_test", kind, s, time.Now())
			_, err = reader.Read(payload, sig)
			require.ErrorIs(t, err, notices.ErrInvalidNote)
			delete(meta, key)
		}
		for _, mode := range []any{nil, true} {
			s["livemode"] = mode
			payload, sig = stripe_gateway.Signed("evt_test", kind, s, time.Now())
			_, err = reader.Read(payload, sig)
			require.ErrorIs(t, err, notices.ErrInvalidNote)
		}
	}
}

func TestSignedTopUpRefundsRequestVerificationAndLossesReferenceTheIntent(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second)
	var ch map[string]any
	require.NoError(t, json.Unmarshal([]byte(topUpCharge), &ch))
	ch["metadata"] = map[string]string{"shekel_order_id": topUpID}
	for _, amount := range []uint32{300, 500, 500, 300, 950} {
		ch["amount_refunded"], ch["refunded"] = amount, amount == 950
		body, sig := stripe_gateway.Signed("evt_test", stripe.EventTypeChargeRefunded, ch, at)
		n := read(t, body, sig)
		assert.Equal(t, notices.TopUpRefund, n.Kind)
		assert.Equal(t, wallet.Reversal{Intent: "pi_top", Charge: "ch_top", At: at}, n.Reversal)
	}
	for key, value := range map[string]any{
		"amount_refunded": 951, "refunded": false, "livemode": nil, "currency": "usd", "paid": false, "payment_intent": nil,
		"metadata": map[string]string{"shekel_order_id": topUpID, "plan": "month"},
	} {
		original := ch[key]
		ch[key] = value
		body, sig := stripe_gateway.Signed("evt_test", stripe.EventTypeChargeRefunded, ch, at)
		_, err := stripe_gateway.NewReader(stripe_gateway.TestSecret).Read(body, sig)
		require.ErrorIs(t, err, notices.ErrInvalidNote, key)
		ch[key] = original
	}
	ch["metadata"] = map[string]string{"plan": "month"}
	body, sig := stripe_gateway.Signed("evt_test", stripe.EventTypeChargeRefunded, ch, at)
	legacy := read(t, body, sig)
	assert.Equal(t, notices.TakenBack, legacy.Kind)
	assert.Empty(t, legacy.Reversal.Intent)
	ch["amount_refunded"], ch["refunded"] = 400, false
	body, sig = stripe_gateway.Signed("evt_test", stripe.EventTypeChargeRefunded, ch, at)
	assert.Equal(t, notices.Ignored, read(t, body, sig).Kind)
	delete(ch, "metadata")
	body, sig = stripe_gateway.Signed("evt_test", stripe.EventTypeChargeRefunded, ch, at)
	assert.Equal(t, notices.TopUpRefund, read(t, body, sig).Kind)
	body, sig = stripe_gateway.Signed("evt_test", stripe.EventTypeChargeDisputeClosed, stripe_gateway.Dispute("pi_top", "lost"), at)
	assert.Equal(t, wallet.Reversal{Intent: "pi_top", At: at}, read(t, body, sig).Reversal)
}

func TestATopUpCanNeverPayOrRenewASubscription(t *testing.T) {
	meta := stripe_gateway.Metadata(account, submission, "month")
	meta["shekel_order_id"] = topUpID
	for kind, object := range map[stripe.EventType]map[string]any{
		stripe.EventTypeInvoicePaid:                 stripe_gateway.Invoice("in_1", "sub_1", meta),
		stripe.EventTypeCustomerSubscriptionUpdated: stripe_gateway.Subscription("sub_1", "active", false, time.Now(), meta),
	} {
		body, sig := stripe_gateway.Signed("evt_test", kind, object, time.Now())
		_, err := stripe_gateway.NewReader(stripe_gateway.TestSecret).Read(body, sig)
		require.ErrorIs(t, err, notices.ErrInvalidNote)
	}
}

// Fixture IDs have no bearing on the product classification configured in production.
const (
	fixtureTaxCode = "txcd_12345678"
	liveKey        = "sk_live_fake"
)

func taxedSession(body string, live bool) string {
	body = strings.NewReplacer(
		`"mode":"payment"`, `"mode":"payment","automatic_tax":{"enabled":true,"status":"complete"}`,
		`"unit_amount":950`, `"unit_amount":950,"tax_behavior":"inclusive","product":{"id":"prod_pack","livemode":false,"tax_code":"`+fixtureTaxCode+`"}`,
	).Replace(body)
	if live {
		body = strings.ReplaceAll(body, `"livemode":false`, `"livemode":true`)
	}
	return body
}

func TestTaxInclusiveTopUpUsesTheReservedEURPriceInBothModes(t *testing.T) {
	for _, key := range []string{testKey, "rk_test_fake", liveKey, "rk_live_fake"} {
		t.Run(key, func(t *testing.T) {
			o := topUp(t)
			o.LiveMode, o.TaxCode = strings.Contains(key, "_live_"), fixtureTaxCode
			open := strings.Replace(taxedSession(openTopUp, o.LiveMode), "complete", "requires_location_inputs", 1)
			create, read := &fakeStripe{answer: open}, &fakeStripe{answer: taxedSession(paidTopUp, o.LiveMode)}
			mux := http.NewServeMux()
			mux.Handle("POST /v1/checkout/sessions", create)
			mux.Handle("GET /v1/checkout/sessions/cs_test", read)
			g := gatewayWithKey(t, mux, key).WithTopUps(key, o.LiveMode)
			page, err := g.OpenTopUp(t.Context(), o)
			require.NoError(t, err)
			assert.Equal(t, o.Session, page.Session)
			req := create.last()
			assert.Equal(t, "shekels-"+topUpID, req.header.Get("Idempotency-Key"))
			for k, want := range map[string]string{
				"mode": "payment", "managed_payments[enabled]": "false", "adaptive_pricing[enabled]": "false",
				"allowed_payment_method_types[0]": "card", "payment_intent_data[capture_method]": "automatic",
				"automatic_tax[enabled]": "true", "line_items[0][price_data][tax_behavior]": "inclusive",
				"line_items[0][price_data][product_data][tax_code]": o.TaxCode,
				"line_items[0][price_data][currency]":               "eur", "line_items[0][price_data][unit_amount]": "950",
				"expand[0]": "line_items.data.price.product",
			} {
				assert.Equal(t, want, req.form.Get(k), k)
			}
			result, err := g.TopUpResult(t.Context(), o)
			require.NoError(t, err)
			assert.Equal(t, wallet.Paid, result.State)
			assert.Equal(t, stripe.Bool(o.LiveMode), result.LiveMode)
			assert.Contains(t, read.last().query.Encode(), "line_items.data.price.product")
		})
	}
	g, _ := gateway(t, paidTopUp)
	_, err := g.WithTopUps(testKey, false).TopUpResult(t.Context(), topUp(t))
	require.NoError(t, err, "existing test orders predate Stripe Tax")
}

func TestTopUpsRejectCrossModeKeysOrdersAndInvalidTaxCodesBeforeCallingStripe(t *testing.T) {
	o := topUp(t)
	o.LiveMode, o.TaxCode = true, fixtureTaxCode
	fake := &fakeStripe{}
	g := gatewayWithKey(t, fake, liveKey).WithTopUps(liveKey, true)
	for _, key := range []string{"", "sk_live_", "rk_live_other", "sk_live_other", "pk_live_fake", testKey} {
		client := g.WithTopUps(key, true)
		_, err := client.OpenTopUp(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrUnavailable)
		_, err = client.TopUpResult(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrUnavailable)
	}
	for _, key := range []string{testKey, "rk_test_fake", "pk_live_fake", "sk_live_"} {
		_, err := gatewayWithKey(t, fake, key).WithTopUps(key, true).OpenTopUp(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrUnavailable)
	}
	_, err := g.OpenTopUp(t.Context(), topUp(t))
	require.ErrorIs(t, err, wallet.ErrMismatch)
	_, err = g.TopUpResult(t.Context(), topUp(t))
	require.ErrorIs(t, err, wallet.ErrMismatch)
	for _, code := range []string{"", "12345678", "txcd_", "txcd_1234567", "txcd_123456789", "txcd_1234567a", fixtureTaxCode + " "} {
		o.TaxCode = code
		_, err := g.OpenTopUp(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrMismatch)
		_, err = g.TopUpResult(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrMismatch)
	}
	assert.Empty(t, fake.requests)
}

func TestLiveTopUpRequiresCompleteInclusiveTaxAndExplicitMatchingModes(t *testing.T) {
	o := topUp(t)
	o.LiveMode, o.TaxCode = true, fixtureTaxCode
	failed := strings.Replace(taxedSession(openTopUp, true), `"status":"complete"`, `"status":"failed"`, 1)
	g := gatewayWithKey(t, &fakeStripe{answer: failed}, liveKey).WithTopUps(liveKey, true)
	_, err := g.OpenTopUp(t.Context(), o)
	require.ErrorIs(t, err, wallet.ErrMismatch)
	body := taxedSession(paidTopUp, true)
	for _, change := range [][2]string{
		{`"livemode":true`, `"livemode":null`},
		{`"price_test","livemode":true`, `"price_test","livemode":false`},
		{`"prod_pack","livemode":true`, `"prod_pack","livemode":null`},
		{`"pi_top","livemode":true`, `"pi_top","livemode":null`},
		{`"ch_top","livemode":true`, `"ch_top","livemode":false`},
		{`"payment_intent":"pi_top"`, `"payment_intent":{"id":"pi_top","livemode":false}`},
		{`"amount_total":950`, `"amount_total":1140`},
		{`"enabled":true`, `"enabled":false`},
		{`"status":"complete"`, `"status":"failed"`},
		{`"status":"complete"`, `"status":null`},
		{`"status":"complete"`, `"status":"requires_location_inputs"`},
		{"inclusive", "exclusive"},
		{"tax_code", "other_field"},
		{fixtureTaxCode, "txcd_87654321"},
		{`"mode":"payment"`, `"managed_payments":{"enabled":true},"mode":"payment"`},
		{`"capture_method"`, `"managed_payments":{"enabled":true},"capture_method"`},
	} {
		damaged := strings.Replace(body, change[0], change[1], 1)
		require.NotEqual(t, body, damaged)
		g := gatewayWithKey(t, &fakeStripe{answer: damaged}, liveKey).WithTopUps(liveKey, true)
		_, err := g.TopUpResult(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrMismatch, change)
	}
}

func TestLiveTopUpDisputesRequireTheSameModeAndCompleteList(t *testing.T) {
	o := topUp(t)
	o.LiveMode, o.TaxCode = true, fixtureTaxCode
	body := strings.Replace(taxedSession(paidTopUp, true), `"disputed":false`, `"disputed":true`, 1)
	const lost = `{"object":"list","has_more":false,"data":[{"id":"dp_1","livemode":true,"charge":"ch_top","payment_intent":"pi_top","status":"lost"}]}`
	for _, reply := range []string{
		lost,
		strings.Replace(lost, `"livemode":true`, `"livemode":false`, 1),
		strings.Replace(lost, `"livemode":true,`, "", 1),
		strings.Replace(lost, `"ch_top"`, `{"id":"ch_top","livemode":false}`, 1),
		strings.Replace(lost, `"ch_top"`, `{"id":"ch_top","livemode":true,"payment_intent":"pi_other"}`, 1),
		strings.Replace(lost, `"pi_top"`, `{"id":"pi_top"}`, 1),
		strings.Replace(lost, `"has_more":false,`, "", 1),
	} {
		mux := http.NewServeMux()
		mux.Handle("GET /v1/checkout/sessions/cs_test", &fakeStripe{answer: body})
		mux.Handle("GET /v1/disputes", &fakeStripe{answer: reply})
		result, err := gatewayWithKey(t, mux, liveKey).WithTopUps(liveKey, true).TopUpResult(t.Context(), o)
		if reply != lost {
			require.ErrorIs(t, err, wallet.ErrMismatch, reply)
			continue
		}
		require.NoError(t, err)
		assert.True(t, result.Disputed)
		assert.Equal(t, stripe.Bool(true), result.LiveMode)
	}
}

func TestLiveTopUpNoticesRequireMatchingSignedModesIncludingExpandedReferences(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second)
	reader := stripe_gateway.NewReader(stripe_gateway.TestSecret)
	verify := func(kind stripe.EventType, object map[string]any, envelope any) notices.Notice {
		t.Helper()
		payload, err := json.Marshal(map[string]any{
			"id": "evt_live", "object": "event", "api_version": stripe.APIVersion, "type": kind, "created": at.Unix(),
			"livemode": envelope, "data": map[string]any{"object": object},
		})
		require.NoError(t, err)
		signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: payload, Secret: stripe_gateway.TestSecret, Timestamp: at})
		_, err = reader.WithMode(false).Read(payload, signed.Header)
		require.ErrorIs(t, err, notices.ErrInvalidNote)
		notice, err := reader.WithMode(true).Read(payload, signed.Header)
		if err != nil {
			require.ErrorIs(t, err, notices.ErrInvalidNote)
			return notices.Notice{}
		}
		assert.Equal(t, stripe.Bool(true), notice.LiveMode)
		return notice
	}
	var charge map[string]any
	require.NoError(t, json.Unmarshal([]byte(topUpCharge), &charge))
	charge["metadata"] = map[string]string{"shekel_order_id": topUpID}
	charge["amount_refunded"] = 125
	session := stripe_gateway.Session("cs_test", "pi_top", map[string]any{"shekel_order_id": topUpID})
	dispute := stripe_gateway.Dispute("pi_top", "lost")
	for _, tc := range []struct {
		kind   stripe.EventType
		object map[string]any
		want   notices.Kind
	}{
		{stripe.EventTypeCheckoutSessionCompleted, session, notices.TopUp},
		{stripe.EventTypeCheckoutSessionExpired, session, notices.TopUp},
		{stripe.EventTypeChargeRefunded, charge, notices.TopUpRefund},
		{stripe.EventTypeChargeDisputeClosed, dispute, notices.TakenBack},
	} {
		for _, mode := range []any{nil, false} {
			tc.object["livemode"] = mode
			assert.Empty(t, verify(tc.kind, tc.object, true))
			tc.object["livemode"] = true
			assert.Empty(t, verify(tc.kind, tc.object, mode))
			tc.object["payment_intent"] = map[string]any{"id": "pi_top", "livemode": mode}
			assert.Empty(t, verify(tc.kind, tc.object, true))
			tc.object["payment_intent"] = "pi_top"
		}
		got := verify(tc.kind, tc.object, true)
		assert.Equal(t, tc.want, got.Kind)
		if tc.want == notices.TopUp {
			assert.Equal(t, wallet.Notice{Order: topUpID, Session: "cs_test"}, got.TopUp)
		} else {
			assert.Equal(t, "pi_top", got.Reversal.Intent.String())
			assert.Equal(t, at, got.Reversal.At)
		}
	}
	assert.Equal(t, "ch_top", verify(stripe.EventTypeChargeRefunded, charge, true).Reversal.Charge)
	dispute["charge"] = map[string]any{"id": "ch_top", "livemode": false}
	assert.Empty(t, verify(stripe.EventTypeChargeDisputeClosed, dispute, true))
	charge["metadata"] = map[string]string{"plan": "month"}
	charge["amount_refunded"], charge["refunded"] = 950, true
	legacy := verify(stripe.EventTypeChargeRefunded, charge, true)
	assert.Equal(t, notices.TakenBack, legacy.Kind)
	assert.Empty(t, legacy.Reversal.Intent)
}

func TestUnpublishedTopUpRetriesUseTheOriginalTaxCode(t *testing.T) {
	o := topUp(t)
	o.Session, o.LiveMode, o.TaxCode = "", true, fixtureTaxCode
	fake := &fakeStripe{answer: taxedSession(openTopUp, true)}
	for range 2 {
		g := gatewayWithKey(t, fake, liveKey).WithTopUps(liveKey, true)
		_, err := g.OpenTopUp(t.Context(), o)
		require.NoError(t, err)
		assert.Equal(t, o.TaxCode, fake.last().form.Get("line_items[0][price_data][product_data][tax_code]"))
	}
	require.Len(t, fake.requests, 2)
	assert.Equal(t, fake.requests[0].form, fake.requests[1].form)
	assert.Equal(t, fake.requests[0].header.Get("Idempotency-Key"), fake.requests[1].header.Get("Idempotency-Key"))
}

func refundEntry(id, status string, cents uint32) string {
	return `{"object":"refund","id":"` + id + `","status":"` + status + `","charge":"ch_top","payment_intent":"pi_top","currency":"eur","amount":` + strconv.FormatUint(uint64(cents), 10) + `}`
}

func refundPage(more bool, entries ...string) string {
	return `{"object":"list","has_more":` + strconv.FormatBool(more) + `,"data":[` + strings.Join(entries, ",") + `]}`
}

func TestOnlySuccessfulRefundsRevokeShekelsForRefundFirstAndRecovery(t *testing.T) {
	o := topUp(t)
	o.LiveMode, o.TaxCode = true, fixtureTaxCode
	charge := strings.NewReplacer(`"livemode":false`, `"livemode":true`, `"amount_refunded":0`, `"amount_refunded":300`).Replace(topUpCharge)
	session := strings.Replace(taxedSession(paidTopUp, true), `"amount_refunded":0`, `"amount_refunded":300`, 1)
	refunds := &fakeStripe{}
	mux := http.NewServeMux()
	mux.Handle("GET /v1/charges/ch_top", &fakeStripe{answer: charge})
	mux.Handle("GET /v1/checkout/sessions/cs_test", &fakeStripe{answer: session})
	mux.Handle("GET /v1/refunds", refunds)
	g := gatewayWithKey(t, mux, liveKey).WithTopUps(liveKey, true)
	for _, tc := range []struct {
		first, second string
		want          uint32
	}{
		{"pending", "requires_action", 0},
		{"failed", "canceled", 0},
		{"succeeded", "pending", 125},
		{"succeeded", "failed", 125},
		{"succeeded", "canceled", 125},
		{"succeeded", "succeeded", 300},
	} {
		refunds.mu.Lock()
		refunds.answer = refundPage(false, refundEntry("re_1", tc.first, 125), refundEntry("re_2", tc.second, 175))
		refunds.mu.Unlock()
		verified, err := g.TopUpRefund(t.Context(), "ch_top", "pi_top")
		require.NoError(t, err)
		assert.Equal(t, "ch_top", refunds.last().query.Get("charge"))
		result, err := g.TopUpResult(t.Context(), o)
		require.NoError(t, err)
		assert.Equal(t, wallet.Paid, result.State)
		assert.Equal(t, tc.want, result.RefundedCents)
		assert.Equal(t, verified, result.Refunds)
		switch tc.first {
		case "pending":
			assert.Empty(t, verified)
		case "failed":
			assert.Equal(t, []wallet.Refund{
				{ID: "re_1", Cents: 125, Failed: true}, {ID: "re_2", Cents: 175, Failed: true},
			}, verified)
		}
	}
}

func TestIncompleteDuplicateAndMismatchedRefundsDoNotPost(t *testing.T) {
	charge := strings.Replace(topUpCharge, `"amount_refunded":0`, `"amount_refunded":300`, 1)
	first := refundEntry("re_first", "succeeded", 150)
	second := refundEntry("re_second", "succeeded", 150)
	good := refundPage(false, first, second)
	for _, body := range []string{
		refundPage(false),
		refundPage(false, first),
		refundPage(true, first), // a repeated page must not loop
		refundPage(false, first, first),
		strings.Replace(good, `"has_more":false,`, "", 1),
		strings.Replace(good, "succeeded", "unknown", 1),
		strings.Replace(good, "150", "151", 1),
		strings.Replace(good, "pi_top", "pi_other", 1),
		strings.Replace(good, "ch_top", "ch_other", 1),
		strings.Replace(good, "eur", "usd", 1),
		strings.Replace(good, `"ch_top"`, `{"id":"ch_top","livemode":true}`, 1),
		strings.Replace(good, `"pi_top"`, `{"id":"pi_top"}`, 1),
	} {
		mux := http.NewServeMux()
		mux.Handle("GET /v1/charges/ch_top", &fakeStripe{answer: charge})
		mux.Handle("GET /v1/refunds", &fakeStripe{answer: body})
		g := gatewayFor(t, mux).WithTopUps(testKey, false)
		verified, err := g.TopUpRefund(t.Context(), "ch_top", "pi_top")
		require.ErrorIs(t, err, wallet.ErrMismatch, body)
		assert.Empty(t, verified)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /v1/charges/ch_top", &fakeStripe{answer: charge})
	mux.HandleFunc("GET /v1/refunds", func(w http.ResponseWriter, r *http.Request) {
		page := refundPage(true, first)
		if r.URL.Query().Get("starting_after") == "re_first" {
			page = refundPage(false, second)
		}
		(&fakeStripe{answer: page}).ServeHTTP(w, r)
	})
	g := gatewayFor(t, mux).WithTopUps(testKey, false)
	verified, err := g.TopUpRefund(t.Context(), "ch_top", "pi_top")
	require.NoError(t, err)
	assert.Equal(t, []wallet.Refund{{ID: "re_first", Cents: 150}, {ID: "re_second", Cents: 150}}, verified)
}

func TestRefundTriggerRechecksChargeModeAndBinding(t *testing.T) {
	for _, charge := range []string{
		strings.Replace(topUpCharge, "ch_top", "ch_other", 1),
		strings.Replace(topUpCharge, "pi_top", "pi_other", 1),
		strings.Replace(topUpCharge, `"livemode":false`, `"livemode":true`, 1),
		strings.Replace(topUpCharge, `"livemode":false,`, "", 1),
	} {
		g, _ := gateway(t, charge)
		_, err := g.WithTopUps(testKey, false).TopUpRefund(t.Context(), "ch_top", "pi_top")
		require.ErrorIs(t, err, wallet.ErrMismatch)
	}
}

func TestFailedRefundIsStillReportedByIDAfterItsAmountClearsFromTheCharge(t *testing.T) {
	for _, status := range []string{"failed", "canceled"} {
		mux := http.NewServeMux()
		mux.Handle("GET /v1/charges/ch_top", &fakeStripe{answer: topUpCharge})
		mux.Handle("GET /v1/checkout/sessions/cs_test", &fakeStripe{answer: paidTopUp})
		mux.Handle("GET /v1/refunds", &fakeStripe{answer: refundPage(false, refundEntry("re_late", status, 950))})
		g := gatewayFor(t, mux).WithTopUps(testKey, false)
		want := []wallet.Refund{{ID: "re_late", Cents: 950, Failed: true}}
		refunds, err := g.TopUpRefund(t.Context(), "ch_top", "pi_top")
		require.NoError(t, err)
		assert.Equal(t, want, refunds)
		o := topUp(t)
		o.RefundedCents = 950
		result, err := g.TopUpResult(t.Context(), o)
		require.NoError(t, err)
		assert.Equal(t, want, result.Refunds)
		assert.Zero(t, result.RefundedCents)
	}
}

func TestFailureAfterAnEarlyRefundIsDetectedAtFirstSettlement(t *testing.T) {
	history := refundPage(false, refundEntry("re_early", "failed", 125))
	session := strings.Replace(paidTopUp, `"amount_refunded":0`, `"amount_refunded":0,"refunds":`+history, 1)
	mux := http.NewServeMux()
	mux.Handle("GET /v1/checkout/sessions/cs_test", &fakeStripe{answer: session})
	mux.Handle("GET /v1/refunds", &fakeStripe{answer: history})
	result, err := gatewayFor(t, mux).WithTopUps(testKey, false).TopUpResult(t.Context(), topUp(t))
	require.NoError(t, err)
	assert.Equal(t, []wallet.Refund{{ID: "re_early", Cents: 125, Failed: true}}, result.Refunds)
	assert.Zero(t, result.RefundedCents)
}
