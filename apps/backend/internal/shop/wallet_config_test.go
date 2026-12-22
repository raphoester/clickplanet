package shop

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/create_checkout_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/create_cosmetic_checkout_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_sale_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/list_cosmetics_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/list_plans_handler"
)

func walletConfig() Config {
	return Config{
		Wallet:    WalletConfig{Enabled: true},
		Database:  cppg.Config{Host: "localhost", Port: "5432", User: "test", DBName: "test", SSLMode: "disable", Schema: "shop"},
		Redis:     cpredis.Config{Address: "localhost:6379"},
		Stripe:    StripeConfig{SecretKey: "rk_test_example", WebhookSecret: "whsec_example", ReturnURL: "http://localhost/play"},
		Cosmetics: CosmeticsConfig{Enabled: true, Offers: testOffers()[:7]},
	}
}

func TestWalletDefaultsToSandboxAndNeedsNoManagedPricesForFlagTime(t *testing.T) {
	assert.False(t, Config{}.Wallet.Enabled)
	assert.False(t, Config{}.Wallet.LiveMode)
	assert.False(t, Config{}.Wallet.LocalPayments)
	assert.Empty(t, Config{}.Wallet.TaxCode)
	for _, key := range []string{"rk_test_example", "sk_test_example"} {
		c := walletConfig()
		c.Stripe.SecretKey = key
		require.NoError(t, c.Validate())
		assert.True(t, c.Sells(), "record journeys and require payment before flag review")
	}
	for _, key := range []string{"", "sk_live_example", "rk_live_example", "sk_unknown", "sk_test_", "rk_test_"} {
		c := walletConfig()
		c.Cosmetics = CosmeticsConfig{}
		c.Stripe.SecretKey = key
		require.ErrorContains(t, c.Validate(), "shop.wallet")
	}
	for _, change := range []func(*Config){
		func(c *Config) { c.Stripe.WebhookSecret = "" },
		func(c *Config) { c.Stripe.WebhookSecret = "whsec_" },
		func(c *Config) { c.Wallet.TaxCode = "malformed" },
		func(c *Config) { c.Cosmetics.LiveMode = true },
		func(c *Config) { c.Stripe.SecretKey, c.Cosmetics.LiveMode = "sk_live_example", true },
	} {
		c := walletConfig()
		change(&c)
		require.ErrorContains(t, c.Validate(), "shop.wallet")
	}
}

func TestLiveWalletRequiresExplicitModeTaxCodeAndMatchingStripeConfiguration(t *testing.T) {
	live := walletConfig()
	live.Wallet.LiveMode, live.Cosmetics.LiveMode = true, true
	live.Stripe.ReturnURL = "https://game.example/play"
	live.Wallet.TaxCode = "txcd_12345678"
	for _, key := range []string{"rk_live_example", "sk_live_example"} {
		live.Stripe.SecretKey = key
		require.NoError(t, live.Validate())
	}
	for _, change := range []func(*Config){
		func(c *Config) { c.Wallet.LiveMode = false },
		func(c *Config) { c.Cosmetics.LiveMode = false },
		func(c *Config) { c.Stripe.SecretKey = "rk_test_example" },
		func(c *Config) { c.Stripe.SecretKey = "sk_live_" },
		func(c *Config) { c.Stripe.WebhookSecret = "whsec_" },
		func(c *Config) { c.Stripe.WebhookSecret = "whsec_ " },
		func(c *Config) { c.Stripe.ReturnURL = "http://localhost/play" },
		func(c *Config) { c.Stripe.ReturnURL = "https:///play" },
		func(c *Config) { c.Wallet.TaxCode = "" },
		func(c *Config) { c.Wallet.TaxCode = "txcd_1234567" },
		func(c *Config) { c.Wallet.TaxCode = "txcd_1234567x" },
	} {
		c := live
		change(&c)
		require.ErrorContains(t, c.Validate(), "shop.wallet")
	}
	live.Wallet.PauseTopUps = true
	require.NoError(t, live.Validate())
	art, err := live.cosmeticCatalog()
	require.NoError(t, err)
	direct := live.directCosmetics(art)
	assert.Empty(t, direct.Offers(time.Now()))
	sales := cosmetics.New(cptime.SystemClock{}, direct, nil, nil)
	assert.True(t, sales.AcceptsMode(&live.Cosmetics.LiveMode), "earlier direct orders still accept live notices")
	live.Wallet = WalletConfig{}
	assert.True(t, live.walletLiveMode(), "recovery follows the original live credentials")
}

func TestWalletSwitchPreservesBrowsingButRefusesNewAndResumedDirectCheckouts(t *testing.T) {
	now := time.Now().UTC()
	clock := cptime.NewFixedClock(now)
	c := walletConfig()
	c.Stripe.Plans = PlansConfig{
		Week:  PriceConfig{PriceID: "price_week", Amount: 400, Currency: "eur"},
		Month: PriceConfig{PriceID: "price_month", Amount: 1000, Currency: "eur"},
		Year:  PriceConfig{PriceID: "price_year", Amount: 6000, Currency: "eur"},
	}
	c.Stripe.Sale = SaleConfig{Coupon: "sale", PercentOff: 50, From: now, Until: now.Add(time.Hour)}
	require.NoError(t, c.Validate())
	ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), uuid.NewString()))
	plans, err := c.directPlans()
	require.NoError(t, err)
	listed := list_plans_handler.New(plans, clock)
	page, err := listed.ListPlans(ctx, connect.NewRequest(&shopv1.ListPlansRequest{}))
	require.NoError(t, err)
	assert.Nil(t, page.Msg.GetSale())
	assert.Empty(t, page.Msg.GetPlans())
	promo, err := get_sale_handler.New(listed).GetSale(ctx, connect.NewRequest(&shopv1.GetSaleRequest{}))
	require.NoError(t, err)
	assert.Nil(t, promo.Msg.GetSale())
	assert.Empty(t, promo.Msg.GetPlans())
	checkout := create_checkout_handler.New(create_checkout_usecase.New(clock, plans, nil, create_checkout_usecase.Stores{}, nil))
	for _, previous := range []string{"", uuid.NewString()} {
		_, err := checkout.CreateCheckout(ctx, connect.NewRequest(&shopv1.CreateCheckoutRequest{
			StartsNow: true, Plan: shopv1.Plan_PLAN_MONTH, PreviousCheckoutId: previous, Target: &shopv1.CreateCheckoutRequest_Flag{Flag: "pl"},
		}))
		assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	}
	art, err := c.cosmeticCatalog()
	require.NoError(t, err)
	offers, err := (list_cosmetics_handler.ListCosmeticsHandler{Catalog: art, Clock: clock}).
		ListCosmetics(ctx, connect.NewRequest(&shopv1.ListCosmeticsRequest{}))
	require.NoError(t, err)
	require.Len(t, offers.Msg.GetOffers(), 7)
	buy := create_cosmetic_checkout_handler.CreateCosmeticCheckoutHandler{Sales: cosmetics.New(clock, c.directCosmetics(art), nil, nil)}
	_, err = buy.CreateCosmeticCheckout(ctx, connect.NewRequest(&shopv1.CreateCosmeticCheckoutRequest{
		ProductId: "pack.pl", StartsNow: true, Amount: 500, Currency: "eur",
	}))
	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))

	c.Wallet.Enabled = false
	direct, err := c.directPlans()
	require.NoError(t, err)
	assert.Len(t, direct.Prices(), 3)
	_, runs := direct.SaleAt(now)
	assert.True(t, runs)
	assert.Len(t, c.directCosmetics(art).Offers(now), 7)
}

func TestWalletOnlyCosmeticsCannotEnterDirectCheckout(t *testing.T) {
	now := time.Now().UTC()
	clock := cptime.NewFixedClock(now)
	c := walletConfig()
	direct := c.Cosmetics.Offers
	pack := cosmetics.Offer{
		ProductID: "pack.void", WalletOnly: true, Amount: 500, Currency: "eur",
		Items: []cosmetics.Item{
			{ItemID: "frame.void", Slot: cosmetics.Frame},
			{ItemID: "emotes.void", Slot: cosmetics.EmotePack},
			{ItemID: "effect.void", Slot: cosmetics.Effect},
		},
	}
	c.Cosmetics.Offers = append(c.Cosmetics.Offers, pack)
	listed, err := c.cosmeticCatalog()
	require.NoError(t, err)
	require.Contains(t, listed.Offers(now), pack)

	// Even a direct checkout wired to the full browsing catalog must refuse before reserving an order.
	sales := cosmetics.New(clock, listed, nil, nil)
	_, err = sales.Create(t.Context(), cosmetics.Checkout{
		Product: pack.ProductID, StartsNow: true, Amount: pack.Amount, Currency: pack.Currency,
	})
	require.ErrorIs(t, err, cosmetics.ErrUnavailable)

	c.Wallet.Enabled = false
	listed, err = c.cosmeticCatalog()
	require.NoError(t, err)
	require.Equal(t, direct, listed.Offers(now))
	require.Equal(t, direct, c.directCosmetics(listed).Offers(now))
}

func TestAPackSaleIsWholeLeavesMoneyAndKeepsXsollaOff(t *testing.T) {
	from := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	sale := PackSaleConfig{Name: "christmas", PercentOff: 30, From: from, Until: from.Add(7 * 24 * time.Hour)}
	c := walletConfig()
	c.Wallet.Sale = sale
	require.NoError(t, c.Validate())

	for name, change := range map[string]func(*PackSaleConfig){
		"no end":           func(s *PackSaleConfig) { s.Until = time.Time{} },
		"no percent":       func(s *PackSaleConfig) { s.PercentOff = 0 },
		"no known name":    func(s *PackSaleConfig) { s.Name = "halloween" },
		"a loss on a pack": func(s *PackSaleConfig) { s.PercentOff = 80 },
	} {
		t.Run(name, func(t *testing.T) {
			c := walletConfig()
			c.Wallet.Sale = sale
			change(&c.Wallet.Sale)
			require.ErrorContains(t, c.Validate(), "shop.wallet: ")
		})
	}

	withXsolla := walletConfig()
	withXsolla.Wallet.Sale = sale
	withXsolla.Wallet.Xsolla.Enabled = true
	require.ErrorContains(t, withXsolla.Validate(), "a sale needs xsolla.enabled false")

	dear := walletConfig()
	dear.Wallet.Fees.FixedCents = 160
	require.ErrorContains(t, dear.Validate(), "leave no money", "the 50 pack's €2 would leave nothing")
}
