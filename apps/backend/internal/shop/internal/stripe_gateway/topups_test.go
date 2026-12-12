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
		_, err := g.WithTestTopUps(key).OpenTopUp(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrUnavailable)
		_, err = g.WithTestTopUps(key).TopUpResult(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrUnavailable)
	}
	require.Empty(t, fake.requests)
	for range 2 {
		page, err := g.WithTestTopUps(testKey).OpenTopUp(t.Context(), o)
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
	result, err := g.WithTestTopUps(testKey).TopUpResult(t.Context(), o)
	require.NoError(t, err)
	require.Equal(t, wallet.Result{State: wallet.Paid, Intent: "pi_top", PaidAt: time.Unix(1796083199, 0).UTC(), LiveMode: stripe.Bool(false)}, result)
	req := fake.last()
	assert.Equal(t, http.MethodGet, req.method)
	assert.Equal(t, "/v1/checkout/sessions/cs_test", req.path)
	assert.Contains(t, req.query.Encode(), "payment_intent.latest_charge")
	assert.Contains(t, req.query.Encode(), "line_items")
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
		_, err := g.WithTestTopUps(testKey).TopUpResult(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrMismatch, change[0])
	}
	o.Intent = "pi_other"
	_, err = g.WithTestTopUps(testKey).TopUpResult(t.Context(), o)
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
		r, err := g.WithTestTopUps(testKey).TopUpResult(t.Context(), topUp(t))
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
		g, _ := gateway(t, s)
		r, err := g.WithTestTopUps(testKey).TopUpResult(t.Context(), topUp(t))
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
		r, err := gatewayFor(t, mux).WithTestTopUps(testKey).TopUpResult(t.Context(), topUp(t))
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

func TestSignedTopUpRefundsCarryCumulativeCentsAndLossesReferenceTheIntent(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second)
	var ch map[string]any
	require.NoError(t, json.Unmarshal([]byte(topUpCharge), &ch))
	ch["metadata"] = map[string]string{"shekel_order_id": topUpID}
	for _, amount := range []uint32{300, 500, 500, 300, 950} {
		ch["amount_refunded"], ch["refunded"] = amount, amount == 950
		body, sig := stripe_gateway.Signed("evt_test", stripe.EventTypeChargeRefunded, ch, at)
		n := read(t, body, sig)
		assert.Equal(t, notices.TopUpRefund, n.Kind)
		assert.Equal(t, wallet.Reversal{Intent: "pi_top", Cents: amount, At: at}, n.Reversal)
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
