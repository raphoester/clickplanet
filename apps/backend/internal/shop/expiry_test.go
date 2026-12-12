package shop_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/postgres_checkout_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/usecases/check_expiry_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_checkout_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_checkout_handler/checkout_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
)

// The status check has no way to create or close a page.
type inspection func(context.Context, checkouts.Attempt) (checkouts.Live, error)

func (i inspection) Inspect(ctx context.Context, page checkouts.Attempt) (checkouts.Live, error) {
	return i(ctx, page)
}

func (c checkout) withInspection(clock cptime.Clock, inspect inspection) checkout {
	verify := check_expiry_usecase.New(clock, inspect, postgres_checkout_store.New(c.db))
	limit := cpratelimit.New("expiry-test", cpratelimit.Config{Burst: 1, PerSecond: 1.0 / 15}, clock)
	c.handler = get_my_checkout_handler.New(checkout_query.NewPostgresQuery(c.db).WithExpiryCheck(verify, limit))
	return c
}

func TestTheBuyerCanRecoverAMissedExpiryWithoutPaying(t *testing.T) {
	c := newCheckout(t, plans.Week, "xb")
	store := postgres_checkout_store.New(c.db)
	a := checkouts.Reserved(c.order, plans.Offer{Price: plans.Price{ID: "price_week"}})
	require.NoError(t, store.Reserve(t.Context(), a))
	clock := cptime.NewFixedClock(time.Now())
	calls := 0
	c = c.withInspection(clock, func(ctx context.Context, page checkouts.Attempt) (checkouts.Live, error) {
		calls++
		deadline, ok := ctx.Deadline()
		require.True(t, ok)
		assert.LessOrEqual(t, time.Until(deadline), 3*time.Second)
		assert.Equal(t, checkouts.SessionID("cs_this"), page.Session)
		assert.Equal(t, c.order.Checkout(), page.Order.Checkout())
		assert.Equal(t, c.order.TakeSnapshot().Buyer, page.Order.TakeSnapshot().Buyer)
		assert.Equal(t, c.order.TakeSnapshot().Target, page.Order.TakeSnapshot().Target)
		assert.Equal(t, plans.Week, page.Order.TakeSnapshot().Plan)
		switch calls {
		case 1:
			return checkouts.Live{URL: "open"}, nil
		case 2:
			return checkouts.Live{Expired: true}, context.DeadlineExceeded
		case 3:
			return checkouts.Live{}, nil // Completed, possibly a delayed bank payment.
		default:
			return checkouts.Live{Expired: true}, nil
		}
	})
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PENDING)
	require.NoError(t, store.Bind(t.Context(), c.order.Checkout(), "cs_this"))
	other := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), "00000000-0000-0000-0000-00000000000b"))
	_, err := c.handler.GetMyCheckout(other, connect.NewRequest(&shopv1.GetMyCheckoutRequest{CheckoutId: string(c.order.Checkout())}))
	require.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	require.Zero(t, calls, "an unpublished or foreign session must never reach Stripe")

	shop := checkoutForFlag(t, c)
	use := create_checkout_usecase.Credit{Account: founder, Linked: true, ID: "coins:1", Target: c.order.TakeSnapshot().Target}
	for i := 1; i <= 3; i++ {
		c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PENDING)
		c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PENDING)
		assert.Equal(t, i, calls, "rapid checks still read locally")
		var pending *create_checkout_usecase.InProgress
		require.ErrorAs(t, shop.UseCredit(t.Context(), use), &pending)
		clock.Advance(24 * time.Hour)
	}
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_EXPIRED)
	clock.Advance(time.Hour)
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_EXPIRED)
	assert.Equal(t, 4, calls)
	require.NoError(t, shop.UseCredit(t.Context(), use), "the confirmed expiry was kept for the credit guard")
}

func TestAReceiptArrivingDuringTheExpiryCheckWins(t *testing.T) {
	c := newCheckout(t, plans.Month, "")
	c.save(t) // A session opened before reservations still has a buyer and reference.
	clock := cptime.NewFixedClock(time.Now())
	calls := 0
	c = c.withInspection(clock, func(_ context.Context, page checkouts.Attempt) (checkouts.Live, error) {
		calls++
		assert.Equal(t, c.order.TakeSnapshot().Target, page.Order.TakeSnapshot().Target)
		invoice := stripe_gateway.Invoice("in_first", "sub_this", c.metadata())
		invoice["billing_reason"] = "subscription_create"
		c.send(t, "evt_paid", stripe.EventTypeInvoicePaid, invoice)
		return checkouts.Live{Expired: true}, nil
	})
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PAID)
	clock.Advance(time.Hour)
	c.check(t, shopv1.CheckoutState_CHECKOUT_STATE_PAID)
	assert.Equal(t, 1, calls, "a paid order is never inspected again")
	shop := checkoutForFlag(t, c)
	use := create_checkout_usecase.Credit{Account: founder, Linked: true, ID: "coins:1", Target: c.order.TakeSnapshot().Target}
	var pending *create_checkout_usecase.InProgress
	require.ErrorAs(t, shop.UseCredit(t.Context(), use), &pending)
	assert.Equal(t, c.order.Checkout(), pending.ID)
}
