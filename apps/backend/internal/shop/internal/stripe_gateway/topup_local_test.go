package stripe_gateway_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

const (
	localMethods     = `["card","blik","bancontact","eps","mb_way","satispay"]`
	localAdaptive    = `"adaptive_pricing":{"enabled":true}`
	localPresentment = `"presentment_details":{"presentment_amount":4075,"presentment_currency":"pln"}`
	localBalance     = `"balance_transaction":{"id":"txn_top","source":"ch_top","created":1796083265,
		"reporting_category":"charge","type":"payment","amount":950,"currency":"eur","status":"pending"}`
)

func localSession(body string) string {
	return strings.Replace(body, `"allowed_payment_method_types":["card"]`, `"allowed_payment_method_types":`+localMethods+`,`+localAdaptive, 1)
}

func localPaidTopUp(method string) string {
	presentment := ""
	switch method {
	case "card", "blik":
		presentment = localPresentment + ","
	}
	sessionMethods := `["card"]`
	if method != "card" {
		sessionMethods = `["card","` + method + `"]`
	}
	intentMethods := `["` + method + `"]`
	return strings.NewReplacer(
		`"type":"card"`, `"type":"`+method+`"`,
		`"status":"complete"`, presentment+`"payment_method_types":`+sessionMethods+`,"status":"complete"`,
		`"amount_received":950`, presentment+`"payment_method_types":`+intentMethods+`,"amount_received":950`,
		`"payment_method_details"`, presentment+localBalance+`,"payment_method_details"`,
	).Replace(localSession(paidTopUp))
}

func TestLocalTopUpUsesTheSameFixedEURPriceAndIdempotencyKey(t *testing.T) {
	o := topUp(t)
	o.LocalPayments, o.TaxCode = true, fixtureTaxCode
	// Stripe can offer a regional subset of the configured methods at any point in Checkout.
	body := localSession(taxedSession(openTopUp, false))
	body = strings.Replace(body, localAdaptive, localAdaptive+`,"payment_method_types":["card","bancontact","mb_way"]`, 1)
	g, fake := gateway(t, body)
	client := g.WithTopUps(testKey, false)
	for range 2 {
		page, err := client.OpenTopUp(t.Context(), o)
		require.NoError(t, err)
		assert.Equal(t, o.Session, page.Session)
	}
	require.Len(t, fake.requests, 2)
	assert.Equal(t, fake.requests[0].form, fake.requests[1].form)
	req := fake.last()
	assert.Equal(t, "shekels-"+topUpID, req.header.Get("Idempotency-Key"))
	for key, want := range map[string]string{
		"allowed_payment_method_types[0]": "card", "allowed_payment_method_types[1]": "blik",
		"allowed_payment_method_types[2]": "bancontact", "allowed_payment_method_types[3]": "eps",
		"allowed_payment_method_types[4]": "mb_way", "allowed_payment_method_types[5]": "satispay",
		"adaptive_pricing[enabled]": "true", "managed_payments[enabled]": "false",
		"payment_intent_data[capture_method]": "automatic", "line_items[0][price_data][currency]": "eur",
		"line_items[0][price_data][unit_amount]": "950", "line_items[0][price_data][tax_behavior]": "inclusive",
		"automatic_tax[enabled]": "true", "line_items[0][price_data][product_data][tax_code]": fixtureTaxCode,
	} {
		assert.Equal(t, want, req.form.Get(key), key)
	}
	assert.False(t, req.form.Has("allowed_payment_method_types[6]"))
}

func TestOnlyAnAllowedCapturedPaymentCanFundALocalTopUp(t *testing.T) {
	o := topUp(t)
	o.LocalPayments, o.TaxCode = true, fixtureTaxCode
	for _, method := range []string{"card", "blik", "bancontact", "eps", "mb_way", "satispay"} {
		t.Run(method, func(t *testing.T) {
			g, fake := gateway(t, taxedSession(localPaidTopUp(method), false))
			client := g.WithTopUps(testKey, false)
			r, err := client.TopUpResult(t.Context(), o)
			require.NoError(t, err)
			paidAt := int64(1796083265)
			if method == "card" {
				paidAt = 1796083199
			}
			assert.Equal(t, wallet.Result{State: wallet.Paid, Intent: "pi_top", LiveMode: stripe.Bool(false), PaidAt: time.Unix(paidAt, 0).UTC()}, r)
			assert.Equal(t, "payment_intent.latest_charge.balance_transaction", fake.last().query.Get("expand[2]"))
		})
	}

	base := taxedSession(localPaidTopUp("bancontact"), false)
	for _, tc := range []struct{ field, changed string }{
		{localAdaptive + ",", ""},
		{localAdaptive, `"adaptive_pricing":{"enabled":false}`},
		{localMethods, `["card","blik","bancontact","eps","mb_way","blik"]`},
		{localMethods, `["card","blik","bancontact","eps","mb_way","sepa_debit"]`},
		{`"payment_method_types":["card","bancontact"],"status":"complete"`, `"payment_method_types":["card"],"status":"complete"`},
		{`"payment_method_types":["bancontact"],"amount_received":950`, `"payment_method_types":["card"],"amount_received":950`},
		{`"type":"bancontact"`, `"type":"sepa_debit"`},
		{`"capture_method":"automatic"`, `"capture_method":"manual"`},
		{`"captured":true`, `"captured":false`},
		{`"amount_captured":950`, `"amount_captured":4075`},
		{`"amount":950,"currency":"eur"`, `"amount":4075,"currency":"pln"`},
		{`"currency":"eur","metadata"`, `"currency":"pln","metadata"`},
		{`"reporting_category":"charge"`, `"reporting_category":"refund"`},
		{`"type":"payment","amount"`, `"type":"payment_refund","amount"`},
		{`"status":"pending"`, `"status":"unknown"`},
		{`"source":"ch_top"`, `"source":"ch_other"`},
		{`"created":1796083265`, `"created":1796083188`},
		{fixtureTaxCode, "txcd_87654321"},
		{`"automatic_tax":{"enabled":true,"status":"complete"}`, `"automatic_tax":{"enabled":true,"status":"failed"}`},
		{`"eur_cents":"950"`, `"eur_cents":"940"`},
	} {
		body := strings.Replace(base, tc.field, tc.changed, 1)
		require.NotEqual(t, base, body, tc.field)
		g, _ := gateway(t, body)
		_, err := g.WithTopUps(testKey, false).TopUpResult(t.Context(), o)
		require.ErrorIs(t, err, wallet.ErrMismatch, tc.field)
	}
	g, _ := gateway(t, taxedSession(paidTopUp, false))
	_, err := g.WithTopUps(testKey, false).TopUpResult(t.Context(), o)
	require.ErrorIs(t, err, wallet.ErrMismatch)
	o.LocalPayments = false
	g, _ = gateway(t, base)
	_, err = g.WithTopUps(testKey, false).TopUpResult(t.Context(), o)
	require.ErrorIs(t, err, wallet.ErrMismatch)
	g, _ = gateway(t, strings.Replace(taxedSession(paidTopUp, false), `"type":"card"`, `"type":"bancontact"`, 1))
	_, err = g.WithTopUps(testKey, false).TopUpResult(t.Context(), o)
	require.ErrorIs(t, err, wallet.ErrMismatch)
}

func TestLocalTopUpsRejectP24AndRevolutPay(t *testing.T) {
	o := topUp(t)
	o.LocalPayments = true
	for _, method := range []string{"p24", "revolut_pay"} {
		t.Run(method, func(t *testing.T) {
			// Stripe's effective lists alone cannot authorize an unapproved method.
			g, _ := gateway(t, localPaidTopUp(method))
			result, err := g.WithTopUps(testKey, false).TopUpResult(t.Context(), o)
			require.ErrorIs(t, err, wallet.ErrMismatch)
			assert.Empty(t, result)

			charge := localRefundCharge(method)
			var object map[string]any
			require.NoError(t, json.Unmarshal([]byte(charge), &object))
			body, sig := stripe_gateway.Signed("evt_test", stripe.EventTypeChargeRefunded, object, time.Now())
			_, err = stripe_gateway.NewReader(stripe_gateway.TestSecret).Read(body, sig)
			require.ErrorIs(t, err, notices.ErrInvalidNote)
			g, _ = gateway(t, charge)
			refunds, err := g.WithTopUps(testKey, false).TopUpRefund(t.Context(), "ch_top", "pi_top")
			require.ErrorIs(t, err, wallet.ErrMismatch)
			assert.Empty(t, refunds)
		})
	}
}

func TestLocalPaymentCanWaitForAuthorizationCaptureAndBalanceEvidence(t *testing.T) {
	o := topUp(t)
	o.LocalPayments = true
	awaitingBuyer := localSession(topUpSession + `"status":"open","payment_status":"unpaid","url":"https://checkout.stripe.com/c/pay/cs_test",` + topUpIntent + `,"status":"requires_action","amount_received":0}}`)
	processing := strings.NewReplacer(`"status":"open"`, `"status":"complete"`, `"requires_action"`, `"processing"`).Replace(awaitingBuyer)
	paid := localPaidTopUp("blik")
	awaitingBalance := strings.Replace(paid, localBalance+",", "", 1)
	beforeCharge, _, found := strings.Cut(paid, `"latest_charge":`)
	require.True(t, found)
	awaitingCharge := beforeCharge + `"latest_charge":null}}`
	for _, step := range []struct {
		body string
		want wallet.State
	}{
		{awaitingBuyer, wallet.Pending},
		{strings.Replace(awaitingBuyer, `"requires_action"`, `"requires_confirmation"`, 1), wallet.Pending},
		{strings.Replace(awaitingBuyer, `"status":"open"`, `"status":"expired"`, 1), wallet.Processing},
		{processing, wallet.Processing},
		{awaitingCharge, wallet.Processing},
		{awaitingBalance, wallet.Processing},
		{paid, wallet.Paid},
		{paid, wallet.Paid},
	} {
		g, _ := gateway(t, step.body)
		r, err := g.WithTopUps(testKey, false).TopUpResult(t.Context(), o)
		require.NoError(t, err)
		assert.Equal(t, step.want, r.State)
		assert.Equal(t, step.want == wallet.Paid, !r.PaidAt.IsZero())
		assert.Equal(t, step.want == wallet.Pending, r.URL != "")
		if r.Intent != "" {
			o.Intent = r.Intent
		}
		o.State = r.State
	}
	canceled := strings.Replace(processing, `"status":"processing"`, `"status":"canceled"`, 1)
	g, _ := gateway(t, canceled)
	o.State = wallet.Processing
	r, err := g.WithTopUps(testKey, false).TopUpResult(t.Context(), o)
	require.NoError(t, err)
	assert.Equal(t, wallet.Failed, r.State)
}

func localRefundCharge(method string) string {
	return strings.NewReplacer(
		`"type":"card"`, `"type":"`+method+`"`, `"amount_refunded":0`, `"amount_refunded":125`,
		`"id":"ch_top"`, `"id":"ch_top","metadata":`+topUpMeta,
	).Replace(topUpCharge)
}

func TestLocalTopUpRefundsReconcileInEUR(t *testing.T) {
	o := topUp(t)
	o.LocalPayments = true
	for _, method := range []string{"blik", "bancontact", "eps", "mb_way", "satispay"} {
		t.Run(method, func(t *testing.T) {
			charge := localRefundCharge(method)
			var object map[string]any
			require.NoError(t, json.Unmarshal([]byte(charge), &object))
			body, sig := stripe_gateway.Signed("evt_test", stripe.EventTypeChargeRefunded, object, time.Now())
			n := read(t, body, sig)
			require.Equal(t, notices.TopUpRefund, n.Kind)
			assert.Equal(t, "ch_top", n.Reversal.Charge)
			assert.Equal(t, "pi_top", n.Reversal.Intent.String())

			mux := http.NewServeMux()
			mux.Handle("GET /v1/charges/ch_top", &fakeStripe{answer: charge})
			mux.Handle("GET /v1/checkout/sessions/cs_test", &fakeStripe{answer: strings.Replace(localPaidTopUp(method), `"amount_refunded":0`, `"amount_refunded":125`, 1)})
			mux.Handle("GET /v1/refunds", &fakeStripe{answer: refundPage(false, refundEntry("re_local", "succeeded", 125))})
			g := gatewayFor(t, mux).WithTopUps(testKey, false)
			refunds, err := g.TopUpRefund(t.Context(), n.Reversal.Charge, n.Reversal.Intent)
			require.NoError(t, err)
			assert.Equal(t, []wallet.Refund{{ID: "re_local", Cents: 125}}, refunds)
			result, err := g.TopUpResult(t.Context(), o)
			require.NoError(t, err)
			assert.Equal(t, refunds, result.Refunds)
			assert.EqualValues(t, 125, result.RefundedCents)
		})
	}
}
