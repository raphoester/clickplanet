package shop

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
)

func testOffers() []cosmetics.Offer {
	return []cosmetics.Offer{
		{
			ProductID: "nameplate.aurora", PriceID: "price_testAurora", Amount: 299, Currency: "eur",
			Items: []cosmetics.Item{{ItemID: "nameplate.aurora", Slot: cosmetics.Frame}},
		},
		{
			ProductID: "nameplate.solar", PriceID: "price_testSolar", Amount: 299, Currency: "eur",
			Items: []cosmetics.Item{{ItemID: "nameplate.solar", Slot: cosmetics.Frame}},
		},
		{
			ProductID: "nameplate.tidal", PriceID: "price_testTidal", Amount: 299, Currency: "eur",
			Items: []cosmetics.Item{{ItemID: "nameplate.tidal", Slot: cosmetics.Frame}},
		},
		{
			ProductID: "pack.pl", PriceID: "price_testPoland", Amount: 500, Currency: "eur", Country: "pl",
			Items: []cosmetics.Item{
				{ItemID: "frame.pl", Slot: cosmetics.Frame},
				{ItemID: "emotes.pl", Slot: cosmetics.EmotePack},
				{ItemID: "effect.pl", Slot: cosmetics.Effect},
			},
		},
		{
			ProductID: "pack.pw", PriceID: "price_testPalau", Amount: 500, Currency: "eur", Country: "pw",
			Items: []cosmetics.Item{
				{ItemID: "frame.pw", Slot: cosmetics.Frame},
				{ItemID: "emotes.pw", Slot: cosmetics.EmotePack},
				{ItemID: "effect.pw", Slot: cosmetics.Effect},
			},
		},
		{
			ProductID: "emotes.rivals", PriceID: "price_testRivals", Amount: 199, Currency: "eur",
			Items: []cosmetics.Item{{ItemID: "emotes.rivals", Slot: cosmetics.EmotePack}},
		},
		{
			ProductID: "frame.orbit", PriceID: "price_testOrbit", Amount: 299, Currency: "eur",
			Items: []cosmetics.Item{{ItemID: "frame.orbit", Slot: cosmetics.Frame}},
		},
		{
			ProductID: "supporter.demo", PriceID: "price_testSupporter", Amount: 599, Currency: "eur", Season: "demo",
			Items: []cosmetics.Item{{ItemID: "badge.demo", Slot: cosmetics.Badge}, {ItemID: "frame.demo", Slot: cosmetics.Frame}},
		},
	}
}

func TestCosmeticSalesRequireAnExplicitCatalogAndDefaultToTestMode(t *testing.T) {
	var c Config
	c.Cosmetics.Offers = testOffers()
	catalog, err := c.cosmeticCatalog()
	require.NoError(t, err)
	assert.Empty(t, catalog.Offers(time.Now()))
	c.Cosmetics.Enabled = true
	_, err = c.cosmeticCatalog()
	require.Error(t, err)
	c.Stripe.WebhookSecret = "whsec_fake"
	c.Stripe.SecretKey = "sk_live_fake"
	_, err = c.cosmeticCatalog()
	require.Error(t, err)
	c.Stripe.SecretKey = "rk_test_fake"
	catalog, err = c.cosmeticCatalog()
	require.NoError(t, err)
	assert.Len(t, catalog.Offers(time.Now()), 8)
	c.Cosmetics.Offers = nil
	_, err = c.cosmeticCatalog()
	require.Error(t, err)
}

func TestCosmeticLiveSalesAndPausedRecoveryRequireMatchingStripeConfiguration(t *testing.T) {
	c := Config{
		Stripe:    StripeConfig{WebhookSecret: "whsec_fake"},
		Cosmetics: CosmeticsConfig{Enabled: true, LiveMode: true, Offers: testOffers()},
	}
	for _, key := range []string{"", "rk_test_fake", "sk_test_fake", "sk_unknown"} {
		c.Stripe.SecretKey = key
		_, err := c.cosmeticCatalog()
		require.Error(t, err)
		assert.False(t, c.acceptsCosmetics())
	}
	for _, key := range []string{"rk_live_fake", "sk_live_fake"} {
		c.Stripe.SecretKey = key
		catalog, err := c.cosmeticCatalog()
		require.NoError(t, err)
		require.True(t, catalog.LiveMode)
		assert.NotEmpty(t, catalog.Offers(time.Now()))
	}
	c.Cosmetics.Enabled = false
	c.Cosmetics.Offers = nil
	paused, err := c.cosmeticCatalog()
	require.NoError(t, err)
	assert.Empty(t, paused.Offers(time.Now()))
	assert.True(t, paused.LiveMode)
	assert.True(t, c.acceptsCosmetics())
	c.Stripe.WebhookSecret = ""
	_, err = c.cosmeticCatalog()
	require.Error(t, err)
	c.Cosmetics.LiveMode = false
	_, err = c.cosmeticCatalog()
	require.NoError(t, err, "an older configuration with no cosmetics must still boot")
}

type testCosmeticRPC struct{ handler http.Handler }

func (r *testCosmeticRPC) Mount(build cpbootstrap.ServiceBuilder, interceptors ...connect.Interceptor) error {
	_, r.handler = build(connect.WithInterceptors(interceptors...))
	return nil
}

func (*testCosmeticRPC) Verify(_ context.Context, token, _ string, _ time.Time) (*cpsession.Claims, error) {
	return &cpsession.Claims{Account: cpsession.AccountID(uuid.New()), Linked: token == "linked"}, nil
}

func TestCosmeticRPCMountLeavesOnlyOffersAndWornItemsPublic(t *testing.T) {
	now := time.Now().UTC()
	clock := cptime.NewFixedClock(now)
	offers := testOffers()
	offers[7].StartsAt, offers[7].EndsAt = now, now.Add(time.Hour)
	catalog, err := cosmetics.NewCatalog(offers)
	require.NoError(t, err)
	catalog.LiveMode = true
	rpc := &testCosmeticRPC{}
	require.NoError(t, mountCosmetics(cpbootstrap.Props{RPC: rpc, Sessions: rpc}, clock, nil, catalog, cosmetics.New(clock, cosmetics.Catalog{}, nil, nil), nil))
	ts := httptest.NewServer(rpc.handler)
	t.Cleanup(ts.Close)
	client := shopv1connect.NewCosmeticServiceClient(ts.Client(), ts.URL)
	ctx := t.Context()
	listed, err := client.ListCosmetics(ctx, connect.NewRequest(&shopv1.ListCosmeticsRequest{}))
	require.NoError(t, err)
	require.Len(t, listed.Msg.GetOffers(), 8)
	assert.Equal(t, "demo", listed.Msg.GetOffers()[7].GetSeason())
	for _, offer := range listed.Msg.GetOffers()[:3] {
		assert.Equal(t, shopv1.CosmeticSlot_COSMETIC_SLOT_FRAME, offer.GetItems()[0].GetSlot())
	}
	for i, country := range []string{"pl", "pw"} {
		pack := listed.Msg.GetOffers()[3+i]
		want := &shopv1.CosmeticOffer{
			ProductId: "pack." + country, Country: country, LiveMode: true, Amount: 500, Currency: "eur",
			Items: []*shopv1.CosmeticItem{
				{ItemId: "frame." + country, Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_FRAME},
				{ItemId: "emotes." + country, Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_EMOTE_PACK},
				{ItemId: "effect." + country, Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_EFFECT},
			},
		}
		assert.True(t, proto.Equal(want, pack), "got %v", pack)
	}
	clock.Advance(time.Hour)
	listed, err = client.ListCosmetics(ctx, connect.NewRequest(&shopv1.ListCosmeticsRequest{}))
	require.NoError(t, err)
	assert.Len(t, listed.Msg.GetOffers(), 7)
	_, err = client.GetWornCosmetics(ctx, connect.NewRequest(&shopv1.GetWornCosmeticsRequest{AccountIds: []string{"invalid"}}))
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	_, err = client.GetMyCosmetics(ctx, connect.NewRequest(&shopv1.GetMyCosmeticsRequest{}))
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	_, err = client.GetMyCosmeticOrder(ctx, connect.NewRequest(&shopv1.GetMyCosmeticOrderRequest{}))
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	_, err = client.EquipCosmetic(ctx, connect.NewRequest(&shopv1.EquipCosmeticRequest{}))
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	req := connect.NewRequest(&shopv1.CreateCosmeticCheckoutRequest{ProductId: "frame.orbit", StartsNow: true})
	_, err = client.CreateCosmeticCheckout(ctx, req)
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	req.Header().Set(cpconnect.SessionHeader, "guest")
	_, err = client.CreateCosmeticCheckout(ctx, req)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	req.Header().Set(cpconnect.SessionHeader, "linked")
	_, err = client.CreateCosmeticCheckout(ctx, req)
	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	req.Msg.StartsNow = false
	_, err = client.CreateCosmeticCheckout(ctx, req)
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}

func TestCosmeticOffersRejectInconsistentProductsAndAmbiguousItems(t *testing.T) {
	for _, change := range []func([]cosmetics.Offer){
		func(o []cosmetics.Offer) { o[1].ProductID = o[0].ProductID },
		func(o []cosmetics.Offer) { o[1].PriceID = o[0].PriceID },
		func(o []cosmetics.Offer) { o[1].PriceID = "" },
		func(o []cosmetics.Offer) { o[1].WalletOnly = true },
		func(o []cosmetics.Offer) { o[1].WalletOnly, o[1].PriceID, o[1].Amount = true, "", 0 },
		func(o []cosmetics.Offer) { o[1].WalletOnly, o[1].PriceID, o[1].Currency = true, "", "" },
		func(o []cosmetics.Offer) { o[1].Items = nil },
		func(o []cosmetics.Offer) { o[1].Items = append(o[1].Items, o[1].Items...) },
		func(o []cosmetics.Offer) { o[1].Items[0].Slot = "power" },
		func(o []cosmetics.Offer) { o[1].Items[0].Slot = cosmetics.Nameplate },
		func(o []cosmetics.Offer) { o[1].Items[0].ItemID = "effect.pw" },
		func(o []cosmetics.Offer) { o[1].Amount = 0 },
		func(o []cosmetics.Offer) { o[1].Currency = "EUR" },
		func(o []cosmetics.Offer) { o[1].EndsAt = time.Now(); o[1].StartsAt = o[1].EndsAt },
	} {
		offers := testOffers()
		change(offers)
		_, err := cosmetics.NewCatalog(offers)
		require.Error(t, err)
	}
}
