package stripe_gateway_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
)

const (
	account    = "00000000-0000-0000-0000-00000000000a"
	submission = "00000000-0000-0000-0000-000000000001"
)

func read(t *testing.T, payload []byte, signature string) notices.Notice {
	t.Helper()
	notice, err := stripe_gateway.NewReader(stripe_gateway.TestSecret).Read(payload, signature)
	require.NoError(t, err)
	return notice
}

func TestAWeekPaidIsReadAsAPaymentOfItsOrder(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_1", "pi_1", stripe_gateway.Metadata(account, submission, "week")), now)

	notice := read(t, payload, signature)

	target, err := orders.ParseTarget(submission, "")
	require.NoError(t, err)
	buyer, err := orders.ParseAccountID(account)
	require.NoError(t, err)
	assert.Equal(t, notices.Notice{
		Event: "evt_1", Kind: notices.Paid, At: now, Payment: payments.Charged{
			ID: "cs_1", Intent: "pi_1", Amount: 400, Currency: "eur", At: now, LiveMode: stripe.Bool(false), Order: orders.Snapshot{
				Buyer: buyer, Plan: plans.Week, Target: target,
				AgreedAt: time.Date(2026, 11, 24, 8, 59, 0, 0, time.UTC),
			},
		},
	}, notice)
}

func TestARenewalsInvoiceIsReadAsAPaymentWhoseIntentIsAskedLater(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeInvoicePaid,
		stripe_gateway.Invoice("in_1", "sub_1", stripe_gateway.Metadata(account, submission, "month")), now)

	notice := read(t, payload, signature)

	assert.Equal(t, notices.Paid, notice.Kind)
	assert.True(t, notice.Invoice)
	assert.Equal(t, payments.PaymentID("in_1"), notice.Payment.ID)
	assert.Equal(t, plans.Month, notice.Payment.Order.Plan)
	assert.Empty(t, notice.Payment.Intent)
}

const mail = "mail:e1856fcf-a624-4763-b17c-ee36620bafc7"

func sourced(metadata map[string]any, source string) map[string]any {
	metadata["source"] = source
	return metadata
}

func TestAWeekPaidCarriesTheSourceOfThePageItPaid(t *testing.T) {
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_1", "pi_1", sourced(stripe_gateway.Metadata(account, submission, "week"), mail)),
		time.Now())

	assert.Equal(t, orders.Source(mail), read(t, payload, signature).Payment.Source)
}

// A month's page is paid by the subscription's first invoice; each renewal after pays for no page, though the
// subscription's metadata still names the source: the funnel counts the page once.
func TestOnlyTheFirstInvoiceOfARenewingPlanCarriesItsPagesSource(t *testing.T) {
	first := stripe_gateway.Invoice("in_1", "sub_1", sourced(stripe_gateway.Metadata(account, submission, "month"), mail))
	first["billing_reason"] = "subscription_create"
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeInvoicePaid, first, time.Now())
	assert.Equal(t, orders.Source(mail), read(t, payload, signature).Payment.Source)

	renewal := stripe_gateway.Invoice("in_2", "sub_1", sourced(stripe_gateway.Metadata(account, submission, "month"), mail))
	payload, signature = stripe_gateway.Signed("evt_2", stripe.EventTypeInvoicePaid, renewal, time.Now())
	notice := read(t, payload, signature)
	assert.Equal(t, notices.Paid, notice.Kind, "a renewal still pays its period")
	assert.Empty(t, notice.Payment.Source)
}

// What the funnel counts never holds up a payment's time.
func TestASourceThatDoesNotReadIsNoneAndThePaymentStillCounts(t *testing.T) {
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_1", "pi_1", sourced(stripe_gateway.Metadata(account, submission, "week"), "mail x")),
		time.Now())

	notice := read(t, payload, signature)

	assert.Equal(t, notices.Paid, notice.Kind)
	assert.Empty(t, notice.Payment.Source)
}

func TestAnInvoiceOfAChangeToTheSubscriptionPaysNoPeriod(t *testing.T) {
	for _, reason := range []string{"subscription_update", "manual", "subscription_threshold"} {
		invoice := stripe_gateway.Invoice("in_1", "sub_1", stripe_gateway.Metadata(account, submission, "month"))
		invoice["billing_reason"], invoice["amount_paid"] = reason, 0
		payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeInvoicePaid, invoice, time.Now())

		assert.Equal(t, notices.Ignored, read(t, payload, signature).Kind, reason)
	}
}

func TestARenewingPlansSessionIsLeftToItsInvoice(t *testing.T) {
	session := stripe_gateway.Session("cs_1", "", stripe_gateway.Metadata(account, submission, "month"))
	session["mode"], session["payment_intent"] = "subscription", nil
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeCheckoutSessionCompleted, session, time.Now())

	assert.Equal(t, notices.Ignored, read(t, payload, signature).Kind)
}

func TestASessionNotPaidYetIsLeftToItsLaterEvent(t *testing.T) {
	session := stripe_gateway.Session("cs_1", "pi_1", stripe_gateway.Metadata(account, submission, "week"))
	session["payment_status"] = "unpaid"
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeCheckoutSessionCompleted, session, time.Now())

	assert.Equal(t, notices.Ignored, read(t, payload, signature).Kind)
}

func TestOnlyAnUnambiguousTerminalEventCanReleaseTheCheckout(t *testing.T) {
	meta := stripe_gateway.Metadata(account, submission, "week")
	meta["checkout_id"] = "00000000-0000-0000-0000-000000000002"
	for _, event := range []struct {
		kind   stripe.EventType
		status string
		want   notices.Kind
	}{
		{stripe.EventTypeCheckoutSessionExpired, "expired", notices.Expired},
		{stripe.EventTypeCheckoutSessionAsyncPaymentFailed, "complete", notices.Failed},
	} {
		t.Run(string(event.kind), func(t *testing.T) {
			check := func(status, payment string, intent any, want notices.Kind) {
				t.Helper()
				s := stripe_gateway.Session("cs_test", "", meta)
				s["status"], s["payment_status"], s["payment_intent"] = status, payment, intent
				payload, sig := stripe_gateway.Signed("evt_test", event.kind, s, time.Now())
				assert.Equal(t, want, read(t, payload, sig).Kind, "%s, %s, %v", status, payment, intent)
			}
			for _, status := range []string{"", "open", "expired", "complete"} {
				if status != event.status {
					check(status, "unpaid", nil, notices.Ignored)
				}
			}
			for _, payment := range []string{"", "paid", "no_payment_required", "unknown"} {
				check(event.status, payment, "pi_test", notices.Ignored)
			}
			for _, status := range []string{"", "processing", "succeeded", "requires_capture", "requires_action", "requires_confirmation", "unknown"} {
				check(event.status, "unpaid", map[string]any{"id": "pi_test", "status": status}, notices.Ignored)
			}
			check(event.status, "unpaid", map[string]any{"id": "pi_test", "status": "canceled", "amount_received": 1}, notices.Ignored)
			check(event.status, "unpaid", map[string]any{"id": "pi_test", "status": "canceled", "amount_capturable": 1}, notices.Ignored)
			check(event.status, "unpaid", map[string]any{"id": "pi_test", "status": "canceled"}, event.want)
			if event.want == notices.Expired {
				check(event.status, "unpaid", "pi_test", notices.Ignored)
				check(event.status, "unpaid", nil, event.want)
			} else {
				check(event.status, "unpaid", "pi_test", event.want)
			}
		})
	}
}

func TestADelayedFailureCannotReleaseAnUnsettledSubscriptionOrAPaidInvoice(t *testing.T) {
	meta := stripe_gateway.Metadata(account, submission, "month")
	meta["checkout_id"] = "00000000-0000-0000-0000-000000000002"
	s := stripe_gateway.Session("cs_test", "", meta)
	s["mode"], s["payment_status"], s["payment_intent"] = "subscription", "unpaid", nil
	for _, status := range []string{"incomplete", "active", "past_due"} {
		s["subscription"] = map[string]any{"id": "sub_test", "status": status}
		payload, sig := stripe_gateway.Signed("evt_test", stripe.EventTypeCheckoutSessionAsyncPaymentFailed, s, time.Now())
		assert.Equal(t, notices.Ignored, read(t, payload, sig).Kind, status)
	}
	s["subscription"] = "sub_test"
	s["invoice"] = map[string]any{"id": "in_test", "status": "paid"}
	payload, sig := stripe_gateway.Signed("evt_test", stripe.EventTypeCheckoutSessionAsyncPaymentFailed, s, time.Now())
	assert.Equal(t, notices.Ignored, read(t, payload, sig).Kind)
}

func TestWhatTheShopNeverSoldIsIgnored(t *testing.T) {
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_1", "pi_1", map[string]any{"course": "coaching"}), time.Now())

	notice := read(t, payload, signature)

	assert.Equal(t, notices.Ignored, notice.Kind)
	assert.Contains(t, notice.Why, "not the shop's")
}

func TestAnEventTheShopDoesNotActOnIsIgnored(t *testing.T) {
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeCustomerCreated,
		map[string]any{"id": "cus_1", "object": "customer"}, time.Now())

	assert.Equal(t, notices.Ignored, read(t, payload, signature).Kind)
}

func TestARefundInFullTakesThePaymentBack(t *testing.T) {
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeChargeRefunded,
		stripe_gateway.Charge("pi_1", true), time.Now())

	notice := read(t, payload, signature)

	assert.Equal(t, notices.TakenBack, notice.Kind)
	assert.Equal(t, payments.IntentID("pi_1"), notice.Intent)
}

func TestARefundInPartTakesNothingBack(t *testing.T) {
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeChargeRefunded,
		stripe_gateway.Charge("pi_1", false), time.Now())

	assert.Equal(t, notices.Ignored, read(t, payload, signature).Kind)
}

func TestADisputeLostTakesThePaymentBackAndOneWonDoesNot(t *testing.T) {
	lost, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeChargeDisputeClosed,
		stripe_gateway.Dispute("pi_1", "lost"), time.Now())
	assert.Equal(t, notices.TakenBack, read(t, lost, signature).Kind)

	won, signature := stripe_gateway.Signed("evt_2", stripe.EventTypeChargeDisputeClosed,
		stripe_gateway.Dispute("pi_1", "won"), time.Now())
	assert.Equal(t, notices.Ignored, read(t, won, signature).Kind)
}

func TestASubscriptionIsReadAsItsRenewalsState(t *testing.T) {
	ends := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	metadata := stripe_gateway.Metadata(account, submission, "month")
	for name, c := range map[string]struct {
		kind     stripe.EventType
		status   string
		stopping bool
		state    renewals.State
	}{
		"active":            {stripe.EventTypeCustomerSubscriptionUpdated, "active", false, renewals.Renewing},
		"stopped":           {stripe.EventTypeCustomerSubscriptionUpdated, "active", true, renewals.Stopping},
		"retried":           {stripe.EventTypeCustomerSubscriptionUpdated, "past_due", false, renewals.Renewing},
		"never paid":        {stripe.EventTypeCustomerSubscriptionUpdated, "incomplete_expired", false, renewals.Ended},
		"deleted":           {stripe.EventTypeCustomerSubscriptionDeleted, "canceled", false, renewals.Ended},
		"created, not paid": {stripe.EventTypeCustomerSubscriptionCreated, "incomplete", false, renewals.Ended},
	} {
		t.Run(name, func(t *testing.T) {
			payload, signature := stripe_gateway.Signed("evt_1", c.kind,
				stripe_gateway.Subscription("sub_1", c.status, c.stopping, ends, metadata), time.Now())

			notice := read(t, payload, signature)

			require.Equal(t, notices.Renewal, notice.Kind)
			assert.Equal(t, renewals.SubscriptionID("sub_1"), notice.Renewal.ID)
			assert.Equal(t, c.state, notice.Renewal.State)
			assert.Equal(t, ends, notice.Renewal.PeriodEndsAt)
		})
	}
}

func TestANoticeStripeDidNotSignIsRefused(t *testing.T) {
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_1", "pi_1", stripe_gateway.Metadata(account, submission, "week")), time.Now())

	_, err := stripe_gateway.NewReader("whsec_another").Read(payload, signature)
	require.ErrorIs(t, err, notices.ErrNotStripes)

	_, err = stripe_gateway.NewReader(stripe_gateway.TestSecret).Read(append(payload, ' '), signature)
	require.ErrorIs(t, err, notices.ErrNotStripes, "a payload changed after its signature")
}

func TestANoticeSignedMoreThanFiveMinutesAgoIsRefused(t *testing.T) {
	payload, signature := stripe_gateway.Signed("evt_1", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_1", "pi_1", stripe_gateway.Metadata(account, submission, "week")),
		time.Now().Add(-6*time.Minute))

	_, err := stripe_gateway.NewReader(stripe_gateway.TestSecret).Read(payload, signature)
	require.ErrorIs(t, err, notices.ErrNotStripes)
}

func TestANoticeOfAnotherAPIVersionIsNotRead(t *testing.T) {
	payload, signature := stripe_gateway.SignedIn("2025-08-27.basil", "evt_1", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_1", "pi_1", stripe_gateway.Metadata(account, submission, "week")), time.Now())

	_, err := stripe_gateway.NewReader(stripe_gateway.TestSecret).Read(payload, signature)
	require.ErrorIs(t, err, notices.ErrInvalidNote)
	require.NotErrorIs(t, err, notices.ErrNotStripes)
}

func TestConfiguredStripeModeRejectsOppositeFlagPayments(t *testing.T) {
	session := stripe_gateway.Session("cs_1", "pi_1", stripe_gateway.Metadata(account, submission, "week"))
	reader := stripe_gateway.NewReader(stripe_gateway.TestSecret)
	payload, sig := stripe_gateway.Signed("evt_wrong", stripe.EventTypeCheckoutSessionCompleted, session, time.Now())
	_, err := reader.WithMode(true).Read(payload, sig)
	require.ErrorIs(t, err, notices.ErrInvalidNote)
	notice, err := reader.WithMode(false).Read(payload, sig)
	require.NoError(t, err)
	require.Equal(t, notices.Paid, notice.Kind)
	require.Equal(t, stripe.Bool(false), notice.Payment.LiveMode)

	session["livemode"] = true
	payload, sig = stripe_gateway.Signed("evt_conflict", stripe.EventTypeCheckoutSessionCompleted, session, time.Now())
	_, err = reader.WithMode(false).Read(payload, sig)
	require.ErrorIs(t, err, notices.ErrInvalidNote)
}
