package shop_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/postgres_checkout_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals/postgres_renewal_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/create_checkout_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_source_funnel_handler/funnel_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/use_credit_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
)

// A duplicate request to Stripe with the same idempotency key receives the same page.
type pagesForFlag struct{}

func (pagesForFlag) UseCredit(context.Context, orders.AccountID, orders.Target, string) error {
	return nil
}

func (pagesForFlag) Payable(_ context.Context, _ orders.AccountID, target orders.Target) ([]orders.Target, error) {
	return []orders.Target{target}, nil
}

func (pagesForFlag) Checkout(_ context.Context, order orders.Order, _ plans.Offer) (checkouts.Page, error) {
	session := checkouts.SessionID("cs_" + strings.ReplaceAll(string(order.Checkout()), "-", ""))
	return checkouts.Page{Session: session, URL: "https://checkout.stripe.com/" + session.String()}, nil
}

func (pagesForFlag) Inspect(_ context.Context, a checkouts.Attempt) (checkouts.Live, error) {
	return checkouts.Live{URL: "https://checkout.stripe.com/" + a.Session.String()}, nil
}

func (pagesForFlag) CloseUnpaid(context.Context, checkouts.Attempt) (bool, error) { return true, nil }

func checkoutForFlag(t *testing.T, c checkout) *create_checkout_usecase.UseCase {
	t.Helper()
	catalog, err := plans.NewCatalog(plans.Sale{},
		plans.Price{Plan: plans.Week, ID: "price_week", Amount: 400, Currency: "eur"},
		plans.Price{Plan: plans.Month, ID: "price_month", Amount: 1000, Currency: "eur"},
		plans.Price{Plan: plans.Year, ID: "price_year", Amount: 6000, Currency: "eur"})
	require.NoError(t, err)
	return create_checkout_usecase.New(cptime.SystemClock{}, catalog, pagesForFlag{},
		create_checkout_usecase.Stores{DB: c.db, Renewals: postgres_renewal_store.New(c.db), Checkouts: postgres_checkout_store.New(c.db)}, pagesForFlag{})
}

func askForPage(ctx context.Context, h create_checkout_handler.CreateCheckoutHandler, plan shopv1.Plan, previous string) (*shopv1.CreateCheckoutResponse, error) {
	ctx = cpctx.AddLinkedToContext(cpctx.AddAccountToContext(ctx, founder))
	out, err := h.CreateCheckout(ctx, connect.NewRequest(&shopv1.CreateCheckoutRequest{
		Plan: plan, StartsNow: true, Target: &shopv1.CreateCheckoutRequest_Flag{Flag: "xb"}, Source: "mail:here", PreviousCheckoutId: previous,
	}))
	if err != nil {
		return nil, err //nolint:wrapcheck // the test checks the Connect error.
	}
	return out.Msg, nil
}

func assertPrevious(t *testing.T, err error, id string) {
	t.Helper()
	var refusal *connect.Error
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, connect.CodeAlreadyExists, refusal.Code())
	require.Len(t, refusal.Details(), 1)
	detail, err := refusal.Details()[0].Value()
	require.NoError(t, err)
	assert.Equal(t, id, detail.(*shopv1.CheckoutInProgress).GetCheckoutId())
}

func TestConcurrentTabsShareOneSessionAndSwitchOnlyTheKnownPlan(t *testing.T) {
	c := newCheckout(t, plans.Week, "xb")
	h := create_checkout_handler.New(checkoutForFlag(t, c))
	const n = 6
	var wg sync.WaitGroup
	var responses [n]*shopv1.CreateCheckoutResponse
	var failures [n]error
	for i := range n {
		wg.Go(func() { responses[i], failures[i] = askForPage(t.Context(), h, shopv1.Plan_PLAN_WEEK, "") })
	}
	wg.Wait()
	for i := range n {
		require.NoError(t, failures[i])
		assert.Equal(t, responses[0].GetCheckoutId(), responses[i].GetCheckoutId())
		assert.Equal(t, responses[0].GetUrl(), responses[i].GetUrl())
	}
	opened, err := funnel_query.NewPostgresQuery(c.db, nil).Funnel(t.Context(), []orders.Source{"mail:here"})
	require.NoError(t, err)
	require.Equal(t, uint32(1), opened.GetFunnels()[0].GetOpened())

	first := responses[0].GetCheckoutId()
	_, err = askForPage(t.Context(), h, shopv1.Plan_PLAN_MONTH, "")
	assertPrevious(t, err, first)
	second, err := askForPage(t.Context(), h, shopv1.Plan_PLAN_MONTH, first)
	require.NoError(t, err)
	assert.NotEqual(t, first, second.GetCheckoutId())
	ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), founder))
	status, err := c.handler.GetMyCheckout(ctx, connect.NewRequest(&shopv1.GetMyCheckoutRequest{CheckoutId: first}))
	require.NoError(t, err)
	assert.Equal(t, shopv1.CheckoutState_CHECKOUT_STATE_EXPIRED, status.Msg.GetState())
	_, err = askForPage(t.Context(), h, shopv1.Plan_PLAN_MONTH, first)
	assertPrevious(t, err, first)
}

func TestCreditNamesOnlyTheLinkedBuyersPendingCheckout(t *testing.T) {
	c := newCheckout(t, plans.Week, "xb")
	shop := checkoutForFlag(t, c)
	page, err := askForPage(t.Context(), create_checkout_handler.New(shop), shopv1.Plan_PLAN_WEEK, "")
	require.NoError(t, err)
	spend := use_credit_handler.New(shop)
	req := connect.NewRequest(&shopv1.UseCreditRequest{CreditId: "coins:1", Target: &shopv1.UseCreditRequest_Flag{Flag: "xb"}})
	ctx := cpctx.AddAccountToContext(t.Context(), founder)
	_, err = spend.UseCredit(ctx, req)
	require.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	ctx = cpctx.AddLinkedToContext(ctx)
	_, err = spend.UseCredit(ctx, req)
	assertPrevious(t, err, page.GetCheckoutId())

	session := strings.TrimPrefix(page.GetUrl(), "https://checkout.stripe.com/")
	metadata := c.metadata()
	metadata["checkout_id"] = page.GetCheckoutId()
	c.send(t, "evt_expired", stripe.EventTypeCheckoutSessionExpired, stripe_gateway.ExpiredSession(session, metadata))
	_, err = spend.UseCredit(ctx, req)
	require.NoError(t, err, "expiry releases the credit choice")
}

func TestContradictoryOutcomesCannotAdmitCreditBeforeALatePayment(t *testing.T) {
	c := newCheckout(t, plans.Week, "xb")
	store := postgres_checkout_store.New(c.db)
	require.NoError(t, store.Reserve(t.Context(), checkouts.Reserved(c.order, plans.Offer{Price: plans.Price{ID: "price_week"}})))
	require.NoError(t, store.Bind(t.Context(), c.order.Checkout(), "cs_this"))
	shop := checkoutForFlag(t, c)
	spend := use_credit_handler.New(shop)
	ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), founder))
	req := connect.NewRequest(&shopv1.UseCreditRequest{CreditId: "coins:1", Target: &shopv1.UseCreditRequest_Flag{Flag: "xb"}})
	guarded := func() {
		t.Helper()
		_, err := spend.UseCredit(ctx, req)
		assertPrevious(t, err, string(c.order.Checkout()))
	}

	session := stripe_gateway.Session("cs_this", "pi_this", c.metadata())
	session["status"] = "expired"
	c.send(t, "evt_expired", stripe.EventTypeCheckoutSessionExpired, session)
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PENDING)
	guarded()
	session["status"] = "complete"
	c.send(t, "evt_failed", stripe.EventTypeCheckoutSessionAsyncPaymentFailed, session)
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PENDING)
	guarded()
	session["payment_status"] = "unpaid"
	session["payment_intent"] = map[string]any{"id": "pi_this", "status": "processing"}
	c.send(t, "evt_delayed", stripe.EventTypeCheckoutSessionAsyncPaymentFailed, session)
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PENDING)
	guarded()
	c.send(t, "evt_success", stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded, stripe_gateway.Session("cs_this", "pi_this", c.metadata()))
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PAID)
	guarded()
	require.NoError(t, postgres_payment_store.New(c.db).MarkGranted(t.Context(), "cs_this", time.Now()))
	_, err := spend.UseCredit(ctx, req)
	require.NoError(t, err, "an explicit extension is allowed after delivery")
}

func TestASettledCheckoutWaitsForItsGrantAndRenewal(t *testing.T) {
	t.Run("reserved page", func(t *testing.T) { testSettledCheckout(t, false) })
	t.Run("older page", func(t *testing.T) { testSettledCheckout(t, true) })
}

func testSettledCheckout(t *testing.T, olderPage bool) {
	for _, plan := range []plans.Plan{plans.Week, plans.Month} {
		c := newCheckout(t, plan, "xb")
		h := create_checkout_handler.New(checkoutForFlag(t, c))
		store := postgres_checkout_store.New(c.db)
		if olderPage {
			c.save(t)
		} else {
			reserved := checkouts.Reserved(c.order, plans.Offer{Price: plans.Price{ID: "price_" + plans.PriceID(plan)}})
			require.NoError(t, store.Reserve(t.Context(), reserved))
			require.NoError(t, store.Bind(t.Context(), c.order.Checkout(), "cs_this"))
		}
		if plan == plans.Week {
			c.send(t, "evt_paid", stripe.EventTypeCheckoutSessionCompleted, stripe_gateway.Session("cs_this", "pi_this", c.metadata()))
		} else {
			invoice := stripe_gateway.Invoice("in_first", "sub_this", c.metadata())
			invoice["billing_reason"] = "subscription_create"
			c.send(t, "evt_paid", stripe.EventTypeInvoicePaid, invoice)
		}
		id := string(c.order.Checkout())
		pending := func() orders.CheckoutID {
			t.Helper()
			var a checkouts.Attempt
			require.NoError(t, c.db.InTx(t.Context(), func(ctx context.Context) error {
				var err error
				order := c.order.TakeSnapshot()
				a, err = store.PendingPayment(ctx, order.Buyer, []orders.Target{order.Target})
				if err != nil {
					return fmt.Errorf("read pending flag payment: %w", err)
				}
				return nil
			}))
			return a.Order.Checkout()
		}
		assert.Equal(t, c.order.Checkout(), pending(), "a paid order awaiting its grant still excludes a credit")
		_, err := askForPage(t.Context(), h, shopv1.Plan_PLAN_WEEK, "")
		assertPrevious(t, err, id)
		paid := postgres_payment_store.New(c.db)
		if plan == plans.Week {
			require.NoError(t, paid.MarkGranted(t.Context(), "cs_this", time.Now()))
		} else {
			require.NoError(t, paid.MarkGranted(t.Context(), "in_first", time.Now()))
			_, err = askForPage(t.Context(), h, shopv1.Plan_PLAN_WEEK, "")
			assertPrevious(t, err, id)
			c.send(t, "evt_initial", stripe.EventTypeCustomerSubscriptionCreated,
				stripe_gateway.Subscription("sub_this", "incomplete", false, time.Now().AddDate(0, 1, 0), c.metadata()))
			_, err = askForPage(t.Context(), h, shopv1.Plan_PLAN_WEEK, "")
			assertPrevious(t, err, id)
			c.send(t, "evt_sub", stripe.EventTypeCustomerSubscriptionCreated,
				stripe_gateway.Subscription("sub_this", "active", false, time.Now().AddDate(0, 1, 0), c.metadata()))
			_, err = askForPage(t.Context(), h, shopv1.Plan_PLAN_WEEK, "")
			assertPrevious(t, err, id)
			assert.Empty(t, pending(), "a granted subscription bars a new plan but still accepts credit extensions")
			c.send(t, "evt_off", stripe.EventTypeCustomerSubscriptionDeleted,
				stripe_gateway.Subscription("sub_this", "canceled", false, time.Now().AddDate(0, 1, 0), c.metadata()))
		}
		assert.Empty(t, pending())
		_, err = askForPage(t.Context(), h, shopv1.Plan_PLAN_WEEK, id)
		assertPrevious(t, err, id)
		extra, err := askForPage(t.Context(), h, shopv1.Plan_PLAN_WEEK, "")
		require.NoError(t, err)
		assert.NotEqual(t, id, extra.GetCheckoutId(), "additional time needs its own fresh purchase")
	}
}

func TestOnlyPaymentsDeliveredByTheOldWriterCanSkipGrantAcknowledgement(t *testing.T) {
	for _, plan := range []plans.Plan{plans.Week, plans.Month} {
		c := newCheckout(t, plan, "xb")
		c.save(t)
		shop := checkoutForFlag(t, c)
		ctx := t.Context()
		order := c.order.TakeSnapshot()
		paymentID := payments.PaymentID("cs_this")
		if plan.Renews() {
			paymentID = "in_this"
		}
		// Neither the old page, an old event date nor an unclassified mode proves delivery.
		p, _, err := payments.Pay(payments.Charged{
			ID: paymentID, Order: order, Checkout: c.order.Checkout(), Intent: "pi_this",
			At: time.Now().AddDate(-1, 0, 0), Amount: 400, Currency: "eur",
		})
		require.NoError(t, err)
		require.NoError(t, postgres_payment_store.New(c.db).Save(ctx, p))
		use := create_checkout_usecase.Credit{Account: founder, Linked: true, ID: "coins:1", Target: order.Target}
		var pending *create_checkout_usecase.InProgress
		require.ErrorAs(t, shop.UseCredit(ctx, use), &pending)
		assert.Equal(t, c.order.Checkout(), pending.ID)

		// Model an already drained historical payment without creating a fake grant time or subscription.
		_, err = c.db.On(ctx).ExecContext(ctx, "UPDATE payments SET legacy_delivery = true WHERE id = $1", paymentID.String())
		require.NoError(t, err)
		if plan.Renews() {
			c.send(t, "evt_renewing", stripe.EventTypeCustomerSubscriptionCreated,
				stripe_gateway.Subscription("sub_old", "active", false, time.Now().AddDate(0, 1, 0), c.metadata()))
			_, err = askForPage(ctx, create_checkout_handler.New(shop), shopv1.Plan_PLAN_WEEK, "")
			require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
		}
		require.NoError(t, shop.UseCredit(ctx, use))
		if plan.Renews() {
			c.send(t, "evt_stopped", stripe.EventTypeCustomerSubscriptionDeleted,
				stripe_gateway.Subscription("sub_old", "canceled", false, time.Now().AddDate(0, 1, 0), c.metadata()))
		}
		_, err = askForPage(ctx, create_checkout_handler.New(shop), shopv1.Plan_PLAN_WEEK, "")
		require.NoError(t, err, "an older receipt must not lock the account out of a fresh purchase")
	}
}

func TestLateResponsesCannotCrossAnUnpublishedReservation(t *testing.T) {
	c := newCheckout(t, plans.Week, "xb")
	a := checkouts.Reserved(c.order, plans.Offer{Price: plans.Price{ID: "price_week"}})
	store := postgres_checkout_store.New(c.db)
	require.NoError(t, store.Reserve(t.Context(), a))
	require.NoError(t, store.Retire(t.Context(), a, time.Now()))
	require.Error(t, store.Bind(t.Context(), a.Order.Checkout(), "cs_late"))
	old := c.order.TakeSnapshot()
	replacement, err := orders.Place(old.Buyer, old.Plan, old.Target, true, "", time.Now())
	require.NoError(t, err)
	a.Order = replacement
	require.NoError(t, store.Reserve(t.Context(), a))
	require.NoError(t, store.Bind(t.Context(), a.Order.Checkout(), "cs_open"))
	require.Error(t, store.Retire(t.Context(), a, time.Now()), "a concurrent binder already returned the URL")
	require.Error(t, store.Bind(t.Context(), a.Order.Checkout(), "cs_another"))
}
