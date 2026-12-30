package shop_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics/postgres_cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices/postgres_inbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices/usecases/receive_notice_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/take_back_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/create_cosmetic_checkout_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/equip_cosmetic_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_commerce_report_handler/report_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_cosmetic_order_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_cosmetic_order_handler/order_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_cosmetics_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_cosmetics_handler/inventory_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_worn_cosmetics_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_worn_cosmetics_handler/worn_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/send_emote_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripecontroller/receive_notice_handler"
)

type fakePages struct {
	mu     sync.Mutex
	opened []cosmetics.Order
	lost   bool
	result cosmetics.Result
}

func (f *fakePages) OpenCosmetic(_ context.Context, o cosmetics.Order) (checkouts.Page, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.opened = append(f.opened, o)
	if f.lost {
		return checkouts.Page{}, errors.New("response lost")
	}
	return checkouts.Page{Session: checkouts.SessionID("cs_" + strings.ReplaceAll(string(o.ID), "-", "")), URL: "https://checkout.invalid/page"}, nil
}

func (f *fakePages) CosmeticResult(context.Context, cosmetics.Order) (cosmetics.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.result, nil
}

type collection struct {
	db        *cppg.Postgres
	clock     *cptime.FixedClock
	pages     *fakePages
	store     postgres_cosmetics.Store
	sales     *cosmetics.Sales
	checkout  cosmetics.Checkout
	inventory inventory_query.PostgresQuery
	public    worn_query.PostgresQuery
}

func newCollection(t *testing.T) collection {
	t.Helper()
	return collectionInMode(t, false)
}

func collectionInMode(t *testing.T, live bool) collection {
	t.Helper()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	clock := cptime.NewFixedClock(time.Now().UTC().Truncate(time.Second))
	pages := &fakePages{result: cosmetics.Result{State: cosmetics.Pending, URL: "https://checkout.invalid/page"}}
	buyer, err := orders.ParseAccountID(founder)
	require.NoError(t, err)
	catalog, err := cosmetics.NewCatalog([]cosmetics.Offer{
		{ProductID: "pack.pl", PriceID: "price_testPoland", Amount: 500, Currency: "eur", Country: "pl", Items: []cosmetics.Item{
			{Slot: cosmetics.Frame, ItemID: "frame.pl"}, {Slot: cosmetics.EmotePack, ItemID: "emotes.pl"}, {Slot: cosmetics.Effect, ItemID: "effect.pl"},
		}},
		{ProductID: "pack.pw", PriceID: "price_testPalau", Amount: 500, Currency: "eur", Country: "pw", Items: []cosmetics.Item{
			{Slot: cosmetics.Frame, ItemID: "frame.pw"}, {Slot: cosmetics.EmotePack, ItemID: "emotes.pw"}, {Slot: cosmetics.Effect, ItemID: "effect.pw"},
		}},
		{ProductID: "frame.pl", PriceID: "price_testFrame", Amount: 299, Currency: "eur", Items: []cosmetics.Item{{Slot: cosmetics.Frame, ItemID: "frame.pl"}}},
		{ProductID: "frame.orbit", PriceID: "price_testOrbit", Amount: 299, Currency: "eur", Items: []cosmetics.Item{{Slot: cosmetics.Frame, ItemID: "frame.orbit"}}},
	})
	require.NoError(t, err)
	catalog.LiveMode = live
	store := postgres_cosmetics.New(db).InMode(live)
	return collection{
		db: db, clock: clock, pages: pages, store: store, sales: cosmetics.New(clock, catalog, store, pages),
		checkout:  cosmetics.Checkout{Buyer: buyer, Product: "pack.pl", StartsNow: true, Source: "test", LiveMode: live, Amount: 500, Currency: "eur"},
		inventory: inventory_query.PostgresQuery{DB: db}, public: worn_query.PostgresQuery{DB: db},
	}
}

func (c collection) open(t *testing.T) cosmetics.Order {
	t.Helper()
	page, err := c.sales.Create(t.Context(), c.checkout)
	require.NoError(t, err)
	require.NotEmpty(t, page.URL)
	return c.order(t, page.Order)
}

func (c collection) order(t *testing.T, id cosmetics.OrderID) cosmetics.Order {
	t.Helper()
	o, err := c.store.Order(t.Context(), id)
	require.NoError(t, err)
	return o
}

func (c collection) mine(t *testing.T) *shopv1.GetMyCosmeticsResponse {
	t.Helper()
	mine, err := c.inventory.Mine(t.Context(), c.checkout.Buyer)
	require.NoError(t, err)
	return mine
}

func (c collection) report(t *testing.T, month time.Time) *shopv1.GetCommerceReportResponse {
	t.Helper()
	report, err := report_query.NewPostgresQuery(c.db, nil).Report(t.Context(), month)
	require.NoError(t, err)
	return report
}

func (c collection) worn(t *testing.T) []*shopv1.WornCosmetics {
	t.Helper()
	worn, err := c.public.Worn(t.Context(), []orders.AccountID{c.checkout.Buyer, c.checkout.Buyer})
	require.NoError(t, err)
	return worn.GetWorn()
}

func (c collection) off() *cosmetics.Sales {
	return cosmetics.New(c.clock, cosmetics.Catalog{LiveMode: c.checkout.LiveMode}, c.store, c.pages)
}

func (c collection) webhook() http.Handler {
	inbox := postgres_inbox.New(c.db)
	takeBack := take_back_usecase.New(c.db, inbox, postgres_payment_store.New(c.db), cpoutbox.New(c.db))
	receiver := receive_notice_usecase.WithCosmetics{Sales: c.off(), Plans: receive_notice_usecase.New(nil, takeBack, nil, inbox)}
	return receive_notice_handler.New(stripe_gateway.NewReader(stripe_gateway.TestSecret), receiver, 1<<20)
}

func TestCosmeticBundleConcurrentRetriesReserveEveryItemOnce(t *testing.T) {
	c := newCollection(t)
	const attempts = 12
	pages := make([]cosmetics.Page, attempts)
	errs := make([]error, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Go(func() { pages[i], errs[i] = c.sales.Create(t.Context(), c.checkout) })
	}
	wg.Wait()
	for i, err := range errs {
		require.NoError(t, err)
		assert.Equal(t, pages[0], pages[i])
	}
	assert.NotEmpty(t, pages[0].URL)
	assert.Len(t, c.mine(t).GetPendingOrders(), 1)
	assert.Empty(t, c.mine(t).GetOwned())
	for _, o := range c.pages.opened {
		assert.Equal(t, pages[0].Order, o.ID)
	}
	direct := c.checkout
	direct.Product = "frame.pl"
	_, err := c.sales.Create(t.Context(), direct)
	require.ErrorIs(t, err, cosmetics.ErrReserved)
	require.ErrorIs(t, c.store.Equip(t.Context(), direct.Buyer, cosmetics.Frame, "frame.pl"), cosmetics.ErrNotOwned)
	direct.Buyer = orders.AccountID(uuid.New())
	_, err = c.sales.Create(t.Context(), direct)
	require.NoError(t, err)
}

func TestCosmeticConcurrentBundleAndSingleItemOnlyOpenOneCheckout(t *testing.T) {
	c := newCollection(t)
	want := []cosmetics.Checkout{c.checkout, c.checkout}
	want[1].Product = "frame.pl"
	var pages [2]cosmetics.Page
	var errs [2]error
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range want {
		wg.Go(func() {
			<-start
			pages[i], errs[i] = c.sales.Create(t.Context(), want[i])
		})
	}
	close(start)
	wg.Wait()
	winner := 0
	if errs[0] != nil {
		winner = 1
	}
	require.NoError(t, errs[winner])
	require.ErrorIs(t, errs[1-winner], cosmetics.ErrReserved)
	require.Len(t, c.pages.opened, 1)
	assert.Equal(t, want[winner].Product, c.pages.opened[0].Offer.ProductID)
	assert.Equal(t, c.pages.opened[0].ID, pages[winner].Order)
	assert.Empty(t, pages[1-winner])
	assert.Len(t, c.mine(t).GetPendingOrders(), 1)
	c.pages.result = cosmetics.Result{State: cosmetics.Paid, LiveMode: stripe.Bool(false), Intent: "pi_winner", PaidAt: c.clock.Now()}
	c.clock.Advance(3 * time.Minute)
	require.NoError(t, c.off().Recover(t.Context()))
	assert.Len(t, c.mine(t).GetOwned(), len(c.pages.opened[0].Offer.Items))
	_, err := c.sales.Create(t.Context(), want[1-winner])
	require.ErrorIs(t, err, cosmetics.ErrOwned)
}

func TestCosmeticLostResponseRetriesTheSameSnapshotAndExpiryFreesIt(t *testing.T) {
	c := newCollection(t)
	ctx := t.Context()
	c.pages.lost = true
	_, err := c.sales.Create(ctx, c.checkout)
	require.Error(t, err)
	c.pages.lost = false
	c.clock.Advance(time.Minute)
	c.checkout.Source = "other"
	changed := c.pages.opened[0].Offer
	changed.Amount = 199
	catalog, err := cosmetics.NewCatalog([]cosmetics.Offer{changed})
	require.NoError(t, err)
	_, err = cosmetics.New(c.clock, catalog, c.store, c.pages).Create(ctx, c.checkout)
	require.ErrorIs(t, err, cosmetics.ErrReserved)
	require.Len(t, c.pages.opened, 1)
	page, err := c.sales.Create(ctx, c.checkout)
	require.NoError(t, err)
	require.Len(t, c.pages.opened, 2)
	assert.Equal(t, c.pages.opened[0], c.pages.opened[1])
	assert.Equal(t, "pack.pl", c.mine(t).GetPendingOrders()[0].GetOffer().GetProductId())
	c.pages.result = cosmetics.Result{State: cosmetics.Expired}
	c.clock.Advance(3 * time.Hour)
	require.NoError(t, c.off().Recover(ctx))
	assert.Equal(t, cosmetics.Expired, c.order(t, page.Order).State)
	c.pages.lost = true
	_, err = c.sales.Create(ctx, c.checkout)
	require.Error(t, err)
	c.clock.Advance(3 * time.Hour)
	require.NoError(t, c.off().Recover(ctx))
	assert.Empty(t, c.mine(t).GetPendingOrders())
}

func TestCosmeticRetryAfterLosingTheBoundPageFindsTheOriginalPayment(t *testing.T) {
	c := newCollection(t)
	ctx := t.Context()
	o := c.open(t)
	c.clock.Advance(time.Minute)
	c.pages.result = cosmetics.Result{State: cosmetics.Paid, LiveMode: stripe.Bool(false), Intent: "pi_already", PaidAt: o.AgreedAt.Add(time.Second)}
	page, err := c.sales.Create(ctx, c.checkout)
	require.NoError(t, err)
	assert.Equal(t, cosmetics.Page{Order: o.ID}, page)
	assert.Len(t, c.pages.opened, 1)
	assert.Len(t, c.mine(t).GetOwned(), 3)
	assert.True(t, c.order(t, o.ID).PaidAt.Equal(c.pages.result.PaidAt))
}

func TestCosmeticRetryCannotResumeWithDifferentTerms(t *testing.T) {
	c := newCollection(t)
	ctx := t.Context()
	o := c.open(t)
	for _, change := range []struct {
		name   string
		mutate func(*cosmetics.Offer)
	}{
		{"lower price", func(p *cosmetics.Offer) { p.Amount = 199 }},
		{"Stripe price", func(p *cosmetics.Offer) { p.PriceID = "price_changed" }},
		{"currency", func(p *cosmetics.Offer) { p.Currency = "usd" }},
		{"item", func(p *cosmetics.Offer) { p.Items[0].ItemID = "nameplate.other" }},
		{"item slot", func(p *cosmetics.Offer) { p.Items[0].Slot = cosmetics.Badge }},
		{"partial bundle", func(p *cosmetics.Offer) { p.Items = p.Items[:1] }},
		{"different season", func(p *cosmetics.Offer) { p.Season = "spring" }},
		{"sale window", func(p *cosmetics.Offer) { p.EndsAt = c.clock.Now().Add(time.Hour) }},
	} {
		t.Run(change.name, func(t *testing.T) {
			changed := c.order(t, o.ID).Offer
			change.mutate(&changed)
			catalog, err := cosmetics.NewCatalog([]cosmetics.Offer{changed})
			require.NoError(t, err)
			page, err := cosmetics.New(c.clock, catalog, c.store, c.pages).Create(ctx, c.checkout)
			require.ErrorIs(t, err, cosmetics.ErrReserved)
			assert.Empty(t, page.URL)
			assert.Len(t, c.pages.opened, 1)
			assert.Equal(t, o, c.order(t, o.ID))
		})
	}
	// Reordering the same set of items is safe. The original source and consent timestamp are kept.
	same := c.order(t, o.ID).Offer
	same.Items[0], same.Items[1] = same.Items[1], same.Items[0]
	catalog, err := cosmetics.NewCatalog([]cosmetics.Offer{same})
	require.NoError(t, err)
	page, err := cosmetics.New(c.clock, catalog, c.store, c.pages).Create(ctx, c.checkout)
	require.NoError(t, err)
	assert.Equal(t, o.ID, page.Order)
	assert.NotEmpty(t, page.URL)
}

func TestCosmeticUnboundTimeoutKeepsItemsUntilFixedExpiry(t *testing.T) {
	c := newCollection(t)
	ctx := t.Context()
	c.pages.lost = true
	_, err := c.sales.Create(ctx, c.checkout)
	require.Error(t, err)
	o := c.pages.opened[0]
	c.pages.lost = false
	c.clock.Advance(o.OpenUntil().Sub(c.clock.Now()))
	page, err := c.sales.Create(ctx, c.checkout)
	require.ErrorIs(t, err, cosmetics.ErrReserved)
	assert.Empty(t, page.URL)
	assert.Len(t, c.pages.opened, 1)
	c.clock.Advance(31*time.Minute - time.Second)
	require.NoError(t, c.off().Recover(ctx))
	assert.Equal(t, cosmetics.Pending, c.order(t, o.ID).State)
	competing := c.checkout
	competing.Product = "frame.pl"
	_, err = c.sales.Create(ctx, competing)
	require.ErrorIs(t, err, cosmetics.ErrReserved)
	c.clock.Advance(time.Second)
	require.NoError(t, c.off().Recover(ctx))
	assert.Equal(t, cosmetics.Expired, c.order(t, o.ID).State)
	require.ErrorIs(t, c.store.Bind(ctx, o.ID, "cs_late", c.clock.Now()), cosmetics.ErrMismatch)
	assert.NotEqual(t, o.ID, c.open(t).ID)
}

func TestCosmeticLateBindingCannotBeReleasedByAnUnboundRecoveryRead(t *testing.T) {
	c := newCollection(t)
	ctx := t.Context()
	c.pages.lost = true
	_, err := c.sales.Create(ctx, c.checkout)
	require.Error(t, err)
	o := c.pages.opened[0]
	c.clock.Advance(119 * time.Minute)
	require.NoError(t, c.store.Bind(ctx, o.ID, "cs_late", c.clock.Now()))
	c.clock.Advance(time.Minute)
	require.ErrorIs(t, c.store.Apply(ctx, o, cosmetics.Result{State: cosmetics.Expired}), cosmetics.ErrMismatch)
	assert.Equal(t, cosmetics.Pending, c.order(t, o.ID).State)
	assert.Len(t, c.mine(t).GetPendingOrders(), 1)
}

type emoteChatStub struct {
	calls []*chatv1.PostEmoteRequest
}

func (s *emoteChatStub) PostEmote(
	_ context.Context, req *connect.Request[chatv1.PostEmoteRequest],
) (*connect.Response[chatv1.PostEmoteResponse], error) {
	s.calls = append(s.calls, req.Msg)
	return connect.NewResponse(&chatv1.PostEmoteResponse{Message: &chatv1.ChatMessage{Id: "sent"}}), nil
}

func TestCosmeticSignedDelayedPaymentAndReversalWhileSalesAreOff(t *testing.T) {
	c := newCollection(t)
	ctx := t.Context()
	o := c.open(t)
	endpoint := c.webhook()
	_, err := c.off().Create(ctx, c.checkout)
	require.ErrorIs(t, err, cosmetics.ErrUnavailable)
	session := map[string]any{"id": o.Session, "livemode": false, "metadata": map[string]string{"cosmetic_order_id": string(o.ID)}}
	send := func(id string, kind stripe.EventType, body map[string]any) {
		t.Helper()
		payload, sig := stripe_gateway.Signed(id, kind, body, time.Now())
		assert.Equal(t, http.StatusBadRequest, post(t, endpoint, payload, "bad"))
		require.Equal(t, http.StatusOK, post(t, endpoint, payload, sig))
		require.Equal(t, http.StatusOK, post(t, endpoint, payload, sig))
	}
	c.pages.result = cosmetics.Result{State: cosmetics.Processing, Intent: "pi_pack"}
	send("evt_wait", stripe.EventTypeCheckoutSessionCompleted, session)
	require.Empty(t, c.mine(t).GetOwned())
	chat := &emoteChatStub{}
	emotes := send_emote_handler.SendEmoteHandler{Collection: c.store, Chat: chat}
	const sourceIP = "203.0.113.7"
	guest := cpctx.AddIPToContext(cpctx.AddAccountToContext(ctx, o.Buyer.String()), sourceIP)
	buyer := cpctx.AddLinkedToContext(guest)
	post := connect.NewRequest(&shopv1.SendEmoteRequest{
		PackId: "emotes.pl",
		Message: &chatv1.SendMessageRequest{
			CountryId: "fr", Body: &chatv1.SendMessageRequest_Text{Text: "[Polish eagle celebrates!]"},
			FlagRoom: "fr",
		},
	})
	post.Header().Set("User-Agent", "player")
	canSendEmotes := func() bool {
		t.Helper()
		sent, err := emotes.SendEmote(buyer, post)
		if err != nil {
			require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
			return false
		}
		require.Equal(t, "sent", sent.Msg.GetMessage().GetId())
		return true
	}
	assert.False(t, canSendEmotes())
	require.Empty(t, chat.calls)
	assert.Equal(t, cosmetics.Processing, c.order(t, o.ID).State)
	page, err := c.sales.Create(ctx, c.checkout)
	require.NoError(t, err)
	assert.Empty(t, page.URL)
	assert.Equal(t, o.ID, page.Order)
	c.pages.result = cosmetics.Result{State: cosmetics.Paid, LiveMode: stripe.Bool(false), Intent: "pi_pack", PaidAt: c.clock.Now()}
	send("evt_paid", stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded, session)
	assert.Equal(t, cosmetics.Paid, c.order(t, o.ID).State)
	assert.Len(t, c.mine(t).GetOwned(), 3)
	assert.Empty(t, c.mine(t).GetPendingOrders())
	assert.Empty(t, c.worn(t))
	assert.True(t, canSendEmotes())
	_, guestErr := emotes.SendEmote(guest, post)
	require.Equal(t, connect.CodePermissionDenied, connect.CodeOf(guestErr))
	require.Len(t, chat.calls, 1)
	assert.Equal(t, &chatv1.PostEmoteRequest{
		AccountId: o.Buyer.String(), SourceIp: sourceIP, UserAgent: "player", PackId: "emotes.pl", Message: post.Msg.GetMessage(),
	}, chat.calls[0])
	direct := c.checkout
	direct.Product = "frame.pl"
	_, err = c.sales.Create(ctx, direct)
	require.ErrorIs(t, err, cosmetics.ErrOwned)
	require.NoError(t, c.store.Equip(ctx, o.Buyer, cosmetics.Frame, "frame.pl"))
	require.ErrorIs(t, c.store.Equip(ctx, o.Buyer, cosmetics.Frame, "nameplate.pl"), cosmetics.ErrNotOwned)
	require.Len(t, c.worn(t), 1)
	assert.Equal(t, founder, c.worn(t)[0].GetAccountId())
	assert.Equal(t, "frame.pl", c.worn(t)[0].GetItems()[0].GetItemId())
	require.NoError(t, c.store.Equip(ctx, o.Buyer, cosmetics.Frame, ""))
	assert.Empty(t, c.worn(t))
	require.NoError(t, c.store.Equip(ctx, o.Buyer, cosmetics.Frame, "frame.pl"))
	send("evt_partial", stripe.EventTypeChargeRefunded, stripe_gateway.Charge("pi_pack", false))
	assert.Len(t, c.mine(t).GetWorn(), 1)
	send("evt_full", stripe.EventTypeChargeRefunded, stripe_gateway.Charge("pi_pack", true))
	send("evt_late", stripe.EventTypeCheckoutSessionCompleted, session)
	assert.Equal(t, cosmetics.Reversed, c.order(t, o.ID).State)
	assert.False(t, canSendEmotes())
	require.Len(t, chat.calls, 1)
	assert.Empty(t, c.mine(t).GetOwned())
	assert.Empty(t, c.worn(t))
	replacement := c.open(t)
	assert.NotEqual(t, o.ID, replacement.ID)
	send("evt_repeat", stripe.EventTypeChargeDisputeClosed, stripe_gateway.Dispute("pi_pack", "lost"))
	assert.Len(t, c.mine(t).GetPendingOrders(), 1)
}

func TestCosmeticEarlyAndRacingRefundsCannotLeaveAGrant(t *testing.T) {
	c := newCollection(t)
	for i := range 6 {
		o := c.open(t)
		intent := payments.IntentID("pi_" + o.Session.String())
		notice := cosmetics.Notice{Order: o.ID, Session: o.Session}
		if i >= 2 {
			c.pages.result = cosmetics.Result{State: cosmetics.Processing, Intent: intent}
			require.NoError(t, c.sales.Confirm(t.Context(), notice))
		}
		c.pages.result = cosmetics.Result{State: cosmetics.Paid, LiveMode: stripe.Bool(false), Intent: intent, PaidAt: c.clock.Now()}
		refund := func() error { return c.sales.Reverse(t.Context(), intent, c.clock.Now()) }
		if i == 0 {
			require.NoError(t, refund())
		}
		var wg sync.WaitGroup
		var reversed, confirmed error
		wg.Go(func() { reversed = refund() })
		wg.Go(func() { confirmed = c.off().Confirm(t.Context(), notice) })
		wg.Wait()
		require.NoError(t, reversed)
		require.NoError(t, confirmed)
		assert.Equal(t, cosmetics.Reversed, c.order(t, o.ID).State)
		assert.True(t, c.order(t, o.ID).PaidAt.Equal(c.pages.result.PaidAt))
		assert.Empty(t, c.mine(t).GetOwned())
	}
}

func TestCosmeticRefundWaitsForProofOfPaymentAndRecoveryKeepsItsMonth(t *testing.T) {
	c := collectionInMode(t, true)
	ctx := t.Context()
	dec := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	nov := dec.AddDate(0, -1, 0)
	c.clock.Advance(dec.Add(-time.Minute).Sub(c.clock.Now()))
	o := c.open(t)
	notice := cosmetics.Notice{Order: o.ID, Session: o.Session}
	const intent = payments.IntentID("pi_processing")
	c.pages.result = cosmetics.Result{State: cosmetics.Processing, Intent: intent}
	require.NoError(t, c.sales.Confirm(ctx, notice))
	require.Equal(t, intent, c.order(t, o.ID).Intent)
	c.clock.Advance(time.Minute)
	refunded := c.clock.Now()
	require.NoError(t, c.off().Reverse(ctx, intent, refunded))
	require.NoError(t, c.off().Confirm(ctx, notice)) // Stripe still shows processing.
	unconfirmed := c.order(t, o.ID)
	assert.Equal(t, cosmetics.Reversed, unconfirmed.State)
	assert.True(t, unconfirmed.PaidAt.IsZero())
	assert.Empty(t, c.mine(t).GetOwned())
	assert.Empty(t, c.mine(t).GetPendingOrders())
	assert.Empty(t, c.report(t, nov).GetCurrencies())
	assert.Empty(t, c.report(t, dec).GetCurrencies())

	// A replacement paid in December is known first. Recover November's missing
	// payment only after that grant, without taking it away or granting twice.
	replacement := c.open(t)
	require.NotEqual(t, o.ID, replacement.ID)
	c.pages.result = cosmetics.Result{State: cosmetics.Paid, Intent: "pi_again", PaidAt: dec, LiveMode: stripe.Bool(true)}
	require.NoError(t, c.sales.Confirm(ctx, cosmetics.Notice{Order: replacement.ID, Session: replacement.Session}))
	require.NoError(t, c.store.Equip(ctx, o.Buyer, cosmetics.Frame, "frame.pl"))
	assert.Zero(t, c.report(t, dec).GetRepeatBuyers())
	c.clock.Advance(5 * time.Minute)
	paid := dec.Add(-time.Second)
	c.pages.result = cosmetics.Result{State: cosmetics.Paid, Intent: intent, PaidAt: paid, LiveMode: stripe.Bool(true)}
	require.NoError(t, c.off().Recover(ctx))
	require.NoError(t, c.off().Reverse(ctx, intent, c.clock.Now()))
	require.NoError(t, c.off().Confirm(ctx, notice))
	recovered := c.order(t, o.ID)
	assert.Equal(t, cosmetics.Reversed, recovered.State)
	assert.True(t, paid.Equal(recovered.PaidAt))
	var reversedAt time.Time
	require.NoError(t, c.db.On(ctx).QueryRowContext(ctx, `SELECT reversed_at FROM cosmetic_orders WHERE id=$1`, o.ID).Scan(&reversedAt))
	assert.True(t, refunded.Equal(reversedAt))
	assert.Len(t, c.mine(t).GetOwned(), 3)
	assert.Len(t, c.worn(t), 1)
	november, december := c.report(t, nov), c.report(t, dec)
	require.Len(t, november.GetCurrencies(), 1)
	require.Len(t, december.GetCurrencies(), 1)
	assert.EqualValues(t, 1, november.GetPayers())
	assert.Zero(t, november.GetRepeatBuyers())
	assert.EqualValues(t, 1, november.GetCurrencies()[0].GetCosmeticOrders())
	assert.EqualValues(t, 500, november.GetCurrencies()[0].GetCosmeticGross())
	assert.EqualValues(t, 1, november.GetCurrencies()[0].GetReversals())
	assert.EqualValues(t, 500, november.GetCurrencies()[0].GetReversedAmount())
	assert.EqualValues(t, 1, december.GetRepeatBuyers())
	assert.EqualValues(t, 1, december.GetCurrencies()[0].GetCharges())
	assert.Zero(t, december.GetCurrencies()[0].GetReversals())
	c.clock.Advance(time.Hour)
	due, err := c.store.Due(ctx, c.clock.Now())
	require.NoError(t, err)
	assert.Empty(t, due)
}

func TestCosmeticReversalBeforeProcessingCannotManufactureACharge(t *testing.T) {
	c := newCollection(t)
	ctx := t.Context()
	o := c.open(t)
	n := cosmetics.Notice{Order: o.ID, Session: o.Session}
	const intent = payments.IntentID("pi_early")
	require.NoError(t, c.sales.Reverse(ctx, intent, c.clock.Now()))
	c.pages.result = cosmetics.Result{State: cosmetics.Processing, Intent: intent}
	require.NoError(t, c.sales.Confirm(ctx, n))
	assert.Equal(t, cosmetics.Reversed, c.order(t, o.ID).State)
	assert.True(t, c.order(t, o.ID).PaidAt.IsZero())
	assert.Empty(t, c.mine(t).GetOwned())
	c.pages.result = cosmetics.Result{State: cosmetics.Paid, LiveMode: stripe.Bool(false), Intent: intent}
	require.ErrorIs(t, c.sales.Confirm(ctx, n), cosmetics.ErrMismatch)
	c.pages.result.PaidAt = c.clock.Now()
	require.NoError(t, c.sales.Confirm(ctx, n))
	assert.Equal(t, cosmetics.Reversed, c.order(t, o.ID).State)
	assert.True(t, c.order(t, o.ID).PaidAt.Equal(c.clock.Now()))
	assert.Empty(t, c.mine(t).GetOwned())
}

func TestCosmeticProcessingExpiryPreservesTheIntentAndRacesAReversal(t *testing.T) {
	c := newCollection(t)
	ctx := t.Context()
	for _, first := range []string{"expiry", "refund", "concurrent"} {
		o := c.open(t)
		intent := payments.IntentID("pi_" + first)
		require.NoError(t, c.store.Apply(ctx, o, cosmetics.Result{State: cosmetics.Processing, Intent: intent}))
		// A stale read without an intent, or with another one, cannot free this order.
		for _, other := range []payments.IntentID{"", "pi_other"} {
			require.ErrorIs(t, c.store.Apply(ctx, o, cosmetics.Result{State: cosmetics.Expired, Intent: other}), cosmetics.ErrMismatch)
		}
		require.Equal(t, cosmetics.Processing, c.order(t, o.ID).State)
		require.Len(t, c.mine(t).GetPendingOrders(), 1)
		expire := func() error { return c.store.Apply(ctx, o, cosmetics.Result{State: cosmetics.Expired, Intent: intent}) }
		reverse := func() error { return c.sales.Reverse(ctx, intent, c.clock.Now()) }
		switch first {
		case "expiry":
			require.NoError(t, expire())
			require.Equal(t, cosmetics.Expired, c.order(t, o.ID).State)
			require.Equal(t, intent, c.order(t, o.ID).Intent)
			require.Empty(t, c.mine(t).GetPendingOrders())
			require.NoError(t, reverse())
		case "refund":
			require.NoError(t, reverse())
			require.NoError(t, expire())
		default:
			var wg sync.WaitGroup
			var expired, reversed error
			wg.Go(func() { expired = expire() })
			wg.Go(func() { reversed = reverse() })
			wg.Wait()
			require.NoError(t, expired)
			require.NoError(t, reversed)
		}
		require.Equal(t, cosmetics.Reversed, c.order(t, o.ID).State)
		assert.True(t, c.order(t, o.ID).PaidAt.IsZero())
		c.pages.result = cosmetics.Result{State: cosmetics.Paid, LiveMode: stripe.Bool(false), Intent: intent, PaidAt: c.clock.Now()}
		require.NoError(t, c.sales.Confirm(ctx, cosmetics.Notice{Order: o.ID, Session: o.Session}))
		assert.True(t, c.order(t, o.ID).PaidAt.Equal(c.clock.Now()))
		assert.Empty(t, c.mine(t).GetOwned())
	}
}

func TestCosmeticStaleAsyncFailureKeepsTheReservationThroughSuccess(t *testing.T) {
	c := newCollection(t)
	c.checkout.Product = "frame.pl"
	o := c.open(t)
	session := map[string]any{"id": o.Session, "livemode": false, "metadata": map[string]string{"cosmetic_order_id": string(o.ID)}}
	endpoint := c.webhook()
	send := func(id string, event stripe.EventType) {
		t.Helper()
		payload, sig := stripe_gateway.Signed(id, event, session, time.Now())
		require.Equal(t, http.StatusOK, post(t, endpoint, payload, sig))
	}
	c.pages.result = cosmetics.Result{State: cosmetics.Processing, Intent: "pi_delayed"}
	send("evt_stale_failure", stripe.EventTypeCheckoutSessionAsyncPaymentFailed)
	assert.Equal(t, cosmetics.Processing, c.order(t, o.ID).State)
	assert.Empty(t, c.mine(t).GetOwned())
	competing := c.checkout
	competing.Product = "pack.pl"
	_, err := c.sales.Create(t.Context(), competing)
	require.ErrorIs(t, err, cosmetics.ErrReserved)

	c.pages.result = cosmetics.Result{State: cosmetics.Paid, LiveMode: stripe.Bool(false), Intent: "pi_delayed", PaidAt: c.clock.Now().Add(time.Second)}
	c.clock.Advance(time.Hour)
	send("evt_expired", stripe.EventTypeCheckoutSessionExpired)
	assert.True(t, c.order(t, o.ID).PaidAt.Equal(c.pages.result.PaidAt))
	send("evt_success", stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded)
	c.pages.result = cosmetics.Result{State: cosmetics.Failed, Intent: "pi_delayed"}
	send("evt_stale_again", stripe.EventTypeCheckoutSessionAsyncPaymentFailed)
	assert.Equal(t, cosmetics.Paid, c.order(t, o.ID).State)
	assert.Len(t, c.mine(t).GetOwned(), 1)
	assert.Empty(t, c.mine(t).GetPendingOrders())
	_, err = c.sales.Create(t.Context(), competing)
	require.ErrorIs(t, err, cosmetics.ErrOwned)
	assert.Len(t, c.pages.opened, 1)
}

func TestCosmeticAsyncFailureReleasesTheBundleAndRecoveryFindsAMissedPayment(t *testing.T) {
	c := newCollection(t)
	o := c.open(t)
	session := map[string]any{"id": o.Session, "livemode": false, "metadata": map[string]string{"cosmetic_order_id": string(o.ID)}}
	c.pages.result = cosmetics.Result{State: cosmetics.Failed, Intent: "pi_failure"}
	payload, sig := stripe_gateway.Signed("evt_failed", stripe.EventTypeCheckoutSessionAsyncPaymentFailed, session, time.Now())
	require.Equal(t, http.StatusOK, post(t, c.webhook(), payload, sig))
	assert.Equal(t, cosmetics.Failed, c.order(t, o.ID).State)
	retry := c.open(t)
	c.pages.result = cosmetics.Result{State: cosmetics.Paid, LiveMode: stripe.Bool(false), Intent: "pi_recovered", PaidAt: c.clock.Now()}
	c.clock.Advance(3 * time.Minute)
	require.NoError(t, c.off().Recover(t.Context()))
	assert.Equal(t, cosmetics.Paid, c.order(t, retry.ID).State)
	assert.Len(t, c.mine(t).GetOwned(), 3)
}

func TestCosmeticReadsAndWritesUseOnlyTheLinkedCaller(t *testing.T) {
	c := newCollection(t)
	o := c.open(t)
	guest := cpctx.AddAccountToContext(t.Context(), founder)
	buyer := cpctx.AddLinkedToContext(guest)
	other := cpctx.AddAccountToContext(buyer, uuid.NewString())
	inventory := get_my_cosmetics_handler.GetMyCosmeticsHandler{Query: c.inventory}
	status := get_my_cosmetic_order_handler.GetMyCosmeticOrderHandler{Query: order_query.PostgresQuery{DB: c.db}}
	equip := equip_cosmetic_handler.EquipCosmeticHandler{Collection: c.store}
	open := create_cosmetic_checkout_handler.CreateCosmeticCheckoutHandler{Sales: c.sales}
	orderReq := connect.NewRequest(&shopv1.GetMyCosmeticOrderRequest{OrderId: string(o.ID)})
	_, err := inventory.GetMyCosmetics(guest, nil)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	_, err = status.GetMyCosmeticOrder(guest, orderReq)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	_, err = open.CreateCosmeticCheckout(guest, connect.NewRequest(&shopv1.CreateCosmeticCheckoutRequest{ProductId: "pack.pl", StartsNow: true}))
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	_, err = equip.EquipCosmetic(guest, connect.NewRequest(&shopv1.EquipCosmeticRequest{Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_FRAME}))
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	_, err = status.GetMyCosmeticOrder(other, orderReq)
	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	mine, err := inventory.GetMyCosmetics(other, nil)
	require.NoError(t, err)
	assert.Empty(t, mine.Msg.GetPendingOrders())
	result, err := status.GetMyCosmeticOrder(buyer, orderReq)
	require.NoError(t, err)
	assert.Equal(t, uint32(500), result.Msg.GetOrder().GetOffer().GetAmount())
	public := get_worn_cosmetics_handler.GetWornCosmeticsHandler{Query: c.public}
	_, err = public.GetWornCosmetics(guest, connect.NewRequest(&shopv1.GetWornCosmeticsRequest{AccountIds: make([]string, 101)}))
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}

func TestCosmeticAnOwnedItemBlocksTheWholeBundleAndSlotsAreIndependent(t *testing.T) {
	c := newCollection(t)
	ctx := t.Context()
	buyer := c.checkout.Buyer
	purchase := func(product cosmetics.ProductID, intent payments.IntentID) {
		t.Helper()
		c.checkout.Product = product
		o := c.open(t)
		c.pages.result = cosmetics.Result{State: cosmetics.Paid, LiveMode: stripe.Bool(false), Intent: intent, PaidAt: c.clock.Now()}
		require.NoError(t, c.sales.Confirm(ctx, cosmetics.Notice{Order: o.ID, Session: o.Session}))
	}
	purchase("frame.pl", "pi_solo")
	c.checkout.Product = "pack.pl"
	_, err := c.sales.Create(ctx, c.checkout)
	require.ErrorIs(t, err, cosmetics.ErrOwned)
	assert.Empty(t, c.mine(t).GetPendingOrders())
	assert.Len(t, c.mine(t).GetOwned(), 1)
	require.NoError(t, c.sales.Reverse(ctx, "pi_solo", c.clock.Now()))
	purchase("pack.pl", "pi_bundle")
	purchase("frame.orbit", "pi_orbit")
	require.NoError(t, c.store.Equip(ctx, buyer, cosmetics.Frame, "frame.pl"))
	require.NoError(t, c.store.Equip(ctx, buyer, cosmetics.EmotePack, "emotes.pl"))
	require.NoError(t, c.store.Equip(ctx, buyer, cosmetics.Effect, "effect.pl"))
	require.NoError(t, c.store.Equip(ctx, buyer, cosmetics.Frame, "frame.orbit"))
	require.Len(t, c.mine(t).GetWorn(), 3)
	require.NoError(t, c.sales.Reverse(ctx, "pi_bundle", c.clock.Now()))
	mine := c.mine(t)
	require.Len(t, mine.GetOwned(), 1)
	require.Len(t, mine.GetWorn(), 1)
	assert.Equal(t, "frame.orbit", mine.GetWorn()[0].GetItemId())
}

func TestCosmeticConfirmationRejectsAnotherSession(t *testing.T) {
	c := newCollection(t)
	o := c.open(t)
	c.pages.result = cosmetics.Result{State: cosmetics.Paid, LiveMode: stripe.Bool(false), Intent: "pi_wrong", PaidAt: c.clock.Now()}
	err := c.sales.Confirm(t.Context(), cosmetics.Notice{Order: o.ID, Session: "cs_wrong"})
	require.ErrorIs(t, err, cosmetics.ErrMismatch)
	assert.Empty(t, c.mine(t).GetOwned())
	assert.Equal(t, cosmetics.Pending, c.order(t, o.ID).State)
}
