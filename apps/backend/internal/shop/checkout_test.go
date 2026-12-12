package shop_test

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/postgres_checkout_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_checkout_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_checkout_handler/checkout_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
)

type checkout struct {
	db       *cppg.Postgres
	order    orders.Order
	endpoint http.Handler
	handler  get_my_checkout_handler.GetMyCheckoutHandler
}

func newCheckout(t *testing.T, plan plans.Plan, flag string) checkout {
	t.Helper()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	buyer, err := orders.ParseAccountID(founder)
	require.NoError(t, err)
	id := submission
	if flag != "" {
		id = ""
	}
	target, err := orders.ParseTarget(id, flag)
	require.NoError(t, err)
	order, err := orders.Place(buyer, plan, target, true, "", time.Now())
	require.NoError(t, err)
	return checkout{db, order, funnelEndpoint(db), get_my_checkout_handler.New(checkout_query.NewPostgresQuery(db))}
}

func (c checkout) save(t *testing.T) {
	t.Helper()
	require.NoError(t, postgres_checkout_store.New(c.db).Save(t.Context(),
		checkouts.Opened(checkouts.Page{Session: "cs_this"}, c.order)))
}

func (c checkout) metadata() map[string]any {
	result := map[string]any{}
	for k, v := range c.order.Metadata() {
		result[k] = v
	}
	return result
}

func (c checkout) send(t *testing.T, id string, kind stripe.EventType, object map[string]any) {
	t.Helper()
	payload, signature := stripe_gateway.Signed(id, kind, object, time.Now())
	require.Equal(t, http.StatusOK, post(t, c.endpoint, payload, signature))
}

func (c checkout) check(t *testing.T, want shopv1.CheckoutState) {
	t.Helper()
	ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), founder))
	req := connect.NewRequest(&shopv1.GetMyCheckoutRequest{CheckoutId: string(c.order.Checkout())})
	response, err := c.handler.GetMyCheckout(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, "private, no-store", response.Header().Get("Cache-Control"))
	assert.Equal(t, want, response.Msg.GetState())
	assert.Equal(t, c.order.TakeSnapshot().Target.Submission(), response.Msg.GetSubmissionId())
	assert.Equal(t, c.order.TakeSnapshot().Target.Flag(), response.Msg.GetFlag())
	expected := map[plans.Plan]shopv1.Plan{
		plans.Week: shopv1.Plan_PLAN_WEEK, plans.Month: shopv1.Plan_PLAN_MONTH, plans.Year: shopv1.Plan_PLAN_YEAR,
	}
	assert.Equal(t, expected[c.order.TakeSnapshot().Plan], response.Msg.GetPlan())
}

func TestOnlyTheBuyerCanConfirmTheExactCheckout(t *testing.T) {
	c := newCheckout(t, plans.Week, "")
	c.save(t)
	buyer := cpctx.AddAccountToContext(t.Context(), founder)
	other := cpctx.AddAccountToContext(t.Context(), "00000000-0000-0000-0000-00000000000b")
	id := string(c.order.Checkout())
	for _, test := range []struct {
		ctx context.Context
		ref string
	}{
		{buyer, id},
		{cpctx.AddLinkedToContext(other), id},
		{cpctx.AddLinkedToContext(buyer), "00000000-0000-0000-0000-00000000000b"},
		{cpctx.AddLinkedToContext(buyer), "cs_this"},
		{cpctx.AddLinkedToContext(buyer), ""},
	} {
		_, err := c.handler.GetMyCheckout(test.ctx, connect.NewRequest(&shopv1.GetMyCheckoutRequest{CheckoutId: test.ref}))
		require.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	}
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PENDING)
	c.send(t, "evt_other", stripe.EventTypeCheckoutSessionCompleted, stripe_gateway.Session("cs_other", "pi_other", c.metadata()))
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PENDING)
	session := stripe_gateway.Session("cs_this", "pi_this", c.metadata())
	session["payment_status"] = "unpaid"
	c.send(t, "evt_wait", stripe.EventTypeCheckoutSessionCompleted, session)
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PENDING)
	session["payment_status"] = "paid"
	c.send(t, "evt_paid", stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded, session)
	c.send(t, "evt_paid", stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded, session)
	c.send(t, "evt_duplicate", stripe.EventTypeCheckoutSessionCompleted, session)
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PAID)
	store := postgres_payment_store.New(c.db)
	payment, err := store.Payment(t.Context(), "cs_this")
	require.NoError(t, err)
	refused, _, _ := payment.Refused(time.Now())
	require.NoError(t, store.Save(t.Context(), refused))
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_REFUND_PENDING)
	c.send(t, "evt_refund", stripe.EventTypeChargeRefunded, stripe_gateway.Charge("pi_this", true))
	c.send(t, "evt_late", stripe.EventTypeCheckoutSessionCompleted, session)
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_REVERSED)
}

func TestOnlyTheFirstInvoiceForTheSameOrderConfirmsASubscription(t *testing.T) {
	c := newCheckout(t, plans.Month, "xb")
	invoice := stripe_gateway.Invoice("in_renewal", "sub_1", c.metadata())
	c.send(t, "evt_cycle", stripe.EventTypeInvoicePaid, invoice)
	for k, v := range map[string]string{"account_id": "00000000-0000-0000-0000-00000000000b", "plan": "year", "flag": "de"} {
		meta := c.metadata()
		meta[k] = v
		wrong := stripe_gateway.Invoice("in_"+k, "sub_other", meta)
		wrong["billing_reason"] = "subscription_create"
		c.send(t, "evt_"+k, stripe.EventTypeInvoicePaid, wrong)
	}
	c.save(t)
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PENDING)
	initial := stripe_gateway.Invoice("in_first", "sub_1", c.metadata())
	initial["billing_reason"] = "subscription_create"
	c.send(t, "evt_first", stripe.EventTypeInvoicePaid, initial)
	c.send(t, "evt_first", stripe.EventTypeInvoicePaid, initial)
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PAID)
	c.send(t, "evt_lost", stripe.EventTypeChargeDisputeClosed, stripe_gateway.Dispute("pi_first", "lost"))
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_REVERSED)
}

func TestAPaymentBeforeItsCheckoutIsSavedIsMatchedLater(t *testing.T) {
	c := newCheckout(t, plans.Year, "xb")
	other := c
	placed := c.order.TakeSnapshot()
	order, err := orders.Place(placed.Buyer, placed.Plan, placed.Target, true, "", placed.AgreedAt)
	require.NoError(t, err)
	other.order = order
	require.NotEqual(t, c.order.Checkout(), other.order.Checkout())
	require.NoError(t, postgres_checkout_store.New(c.db).Save(t.Context(),
		checkouts.Opened(checkouts.Page{Session: "cs_other"}, other.order)))
	initial := stripe_gateway.Invoice("in_first", "sub_1", c.metadata())
	initial["billing_reason"] = "subscription_create"
	initial["amount_paid"] = 6000
	c.send(t, "evt_first", stripe.EventTypeInvoicePaid, initial)
	c.save(t)
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PAID)
	other.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PENDING)
}

func TestOnlyConfirmedCheckoutOutcomesAreShown(t *testing.T) {
	for kind, state := range map[stripe.EventType]shopv1.CheckoutState{
		stripe.EventTypeCheckoutSessionExpired:            shopv1.CheckoutState_CHECKOUT_STATE_EXPIRED,
		stripe.EventTypeCheckoutSessionAsyncPaymentFailed: shopv1.CheckoutState_CHECKOUT_STATE_FAILED,
	} {
		c := newCheckout(t, plans.Week, "")
		failed := stripe_gateway.Session("cs_this", "pi_this", c.metadata())
		failed["payment_status"] = "unpaid"
		if kind == stripe.EventTypeCheckoutSessionExpired {
			failed = stripe_gateway.ExpiredSession("cs_this", c.metadata())
		}
		c.send(t, "evt_failed", kind, failed)
		c.send(t, "evt_failed", kind, failed)
		c.save(t)
		c.check(t, state)
		c.send(t, "evt_late", stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded,
			stripe_gateway.Session("cs_this", "pi_this", c.metadata()))
		c.send(t, "evt_failed_again", kind, failed)
		c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PAID)
	}
}

func TestAReversalBeforePaymentGivesNoTime(t *testing.T) {
	c := newCheckout(t, plans.Week, "")
	c.save(t)
	c.send(t, "evt_first", stripe.EventTypeChargeRefunded, stripe_gateway.Charge("pi_this", true))
	c.send(t, "evt_payment", stripe.EventTypeCheckoutSessionCompleted, stripe_gateway.Session("cs_this", "pi_this", c.metadata()))
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_REVERSED)
	var count int
	require.NoError(t, c.db.On(t.Context()).QueryRowContext(t.Context(), "SELECT count(*) FROM outbox").Scan(&count))
	assert.Zero(t, count)
}

func TestConcurrentNoticesCannotRestoreAReversedPayment(t *testing.T) {
	c := newCheckout(t, plans.Week, "")
	c.save(t)
	events := []event{
		{"evt_first", stripe.EventTypeChargeRefunded, stripe_gateway.Charge("pi_this", true)},
		{"evt_paid", stripe.EventTypeCheckoutSessionCompleted, stripe_gateway.Session("cs_this", "pi_this", c.metadata())},
		{"evt_again", stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded, stripe_gateway.Session("cs_this", "pi_this", c.metadata())},
	}
	var wg sync.WaitGroup
	for _, e := range events {
		wg.Go(func() {
			payload, signature := stripe_gateway.Signed(e.id, e.kind, e.object, time.Now())
			assert.Equal(t, http.StatusOK, post(t, c.endpoint, payload, signature))
		})
	}
	wg.Wait()
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_REVERSED)
	var count int
	require.NoError(t, c.db.On(t.Context()).QueryRowContext(t.Context(),
		"SELECT count(*) FROM outbox WHERE event='shop.v1.PaymentTaken'").Scan(&count))
	assert.LessOrEqual(t, count, 1)
}
