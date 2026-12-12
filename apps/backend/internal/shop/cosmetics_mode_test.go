package shop_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/create_cosmetic_checkout_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
)

func TestLiveCosmeticCheckoutRequiresTheDisplayedPriceAndMode(t *testing.T) {
	c := collectionInMode(t, true)
	ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), founder))
	h := create_cosmetic_checkout_handler.CreateCosmeticCheckoutHandler{Sales: c.sales}
	buy := func(live bool, amount uint32, currency string, allowed bool) {
		t.Helper()
		_, err := h.CreateCosmeticCheckout(ctx, connect.NewRequest(&shopv1.CreateCosmeticCheckoutRequest{
			ProductId: "pack.pl", StartsNow: true, LiveMode: live, Amount: amount, Currency: currency,
		}))
		if allowed {
			require.NoError(t, err)
		} else {
			require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
		}
	}
	buy(false, 0, "", false)
	buy(false, 500, "eur", false)
	buy(true, 0, "", false)
	buy(true, 400, "eur", false)
	buy(true, 499, "eur", false)
	buy(true, 500, "usd", false)
	assert.Empty(t, c.pages.opened)
	assert.Empty(t, c.mine(t).GetPendingOrders())
	buy(true, 500, "eur", true)
	require.Len(t, c.pages.opened, 1)
	assert.True(t, c.pages.opened[0].LiveMode)
	pending := c.mine(t).GetPendingOrders()
	require.Len(t, pending, 1)
	assert.True(t, pending[0].GetOffer().GetLiveMode())
	assert.Equal(t, uint32(500), pending[0].GetOffer().GetAmount())
	buy(true, 400, "eur", false)
	assert.Len(t, c.pages.opened, 1)
}

func TestCosmeticModeGuardsReservationRecoveryAndSettlement(t *testing.T) {
	for _, live := range []bool{false, true} {
		c := collectionInMode(t, live)
		ctx := t.Context()
		o := c.open(t)
		require.Equal(t, live, o.LiveMode)
		require.NoError(t, c.store.CheckMode(ctx))
		other := c.store.InMode(!live)
		require.Error(t, other.CheckMode(ctx))
		_, err := other.Order(ctx, o.ID)
		require.ErrorIs(t, err, cosmetics.ErrUnknown)
		require.ErrorIs(t, other.Bind(ctx, o.ID, o.Session, c.clock.Now()), cosmetics.ErrMismatch)
		c.clock.Advance(3 * time.Minute)
		due, err := other.Due(ctx, c.clock.Now())
		require.NoError(t, err)
		assert.Empty(t, due)
		paid := cosmetics.Result{State: cosmetics.Paid, Intent: "pi_mode", PaidAt: c.clock.Now()}
		require.ErrorIs(t, c.store.Apply(ctx, o, paid), cosmetics.ErrMismatch)
		paid.LiveMode = stripe.Bool(!live)
		require.ErrorIs(t, c.store.Apply(ctx, o, paid), cosmetics.ErrMismatch)
		assert.Empty(t, c.mine(t).GetOwned())
		require.NoError(t, other.Reverse(ctx, paid.Intent, c.clock.Now()))
		paid.LiveMode = stripe.Bool(live)
		c.pages.result = paid
		require.NoError(t, c.off().Recover(ctx))
		assert.Len(t, c.mine(t).GetOwned(), 3)
		require.NoError(t, other.Reverse(ctx, paid.Intent, c.clock.Now()))
		assert.Equal(t, cosmetics.Paid, c.order(t, o.ID).State)
		require.NoError(t, c.store.CheckMode(ctx))
	}
}

func TestPausedLiveCosmeticsRequireMatchingSignedModesForExpiryPaymentAndReversal(t *testing.T) {
	c := collectionInMode(t, true)
	o := c.open(t)
	endpoint := c.webhook()
	send := func(kind stripe.EventType, object map[string]any, envelope, body *bool) int {
		t.Helper()
		object["livemode"] = body
		now := time.Now()
		payload, err := json.Marshal(map[string]any{
			"id": "evt_" + string(o.Session), "object": "event", "type": kind, "created": now.Unix(), "api_version": stripe.APIVersion,
			"livemode": envelope, "data": map[string]any{"object": object},
		})
		require.NoError(t, err)
		signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
			Payload: payload, Secret: stripe_gateway.TestSecret, Timestamp: now,
		})
		return post(t, endpoint, payload, signed.Header)
	}
	session := func() map[string]any {
		return map[string]any{"id": o.Session, "metadata": map[string]string{"cosmetic_order_id": string(o.ID)}}
	}
	live, test := stripe.Bool(true), stripe.Bool(false)
	c.pages.result = cosmetics.Result{State: cosmetics.Expired}
	for _, modes := range [][2]*bool{{test, test}, {live, test}, {test, live}, {nil, live}, {live, nil}} {
		require.Equal(t, http.StatusBadRequest, send(stripe.EventTypeCheckoutSessionExpired, session(), modes[0], modes[1]))
	}
	assert.Equal(t, cosmetics.Pending, c.order(t, o.ID).State)
	require.Equal(t, http.StatusOK, send(stripe.EventTypeCheckoutSessionExpired, session(), live, live))
	assert.Equal(t, cosmetics.Expired, c.order(t, o.ID).State)

	o = c.open(t)
	c.pages.result = cosmetics.Result{State: cosmetics.Paid, Intent: "pi_live", PaidAt: c.clock.Now(), LiveMode: live}
	require.Equal(t, http.StatusBadRequest, send(stripe.EventTypeCheckoutSessionCompleted, session(), test, test))
	assert.Empty(t, c.mine(t).GetOwned())
	require.Equal(t, http.StatusOK, send(stripe.EventTypeCheckoutSessionCompleted, session(), live, live))
	require.Len(t, c.mine(t).GetOwned(), 3)
	charge := stripe_gateway.Charge("pi_live", true)
	require.Equal(t, http.StatusBadRequest, send(stripe.EventTypeChargeRefunded, charge, test, test))
	require.Equal(t, http.StatusBadRequest, send(stripe.EventTypeChargeDisputeClosed, stripe_gateway.Dispute("pi_live", "lost"), live, test))
	assert.Len(t, c.mine(t).GetOwned(), 3)
	require.Equal(t, http.StatusOK, send(stripe.EventTypeChargeRefunded, charge, live, live))
	assert.Empty(t, c.mine(t).GetOwned())
	assert.Equal(t, cosmetics.Reversed, c.order(t, o.ID).State)
}
