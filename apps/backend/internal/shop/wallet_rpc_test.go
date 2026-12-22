package shop_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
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
	"github.com/raphoester/clickplanet.lol-backend/internal/shop"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/margins"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/packsale"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet/postgres_wallet"
)

type walletRPC struct {
	mux     http.ServeMux
	runners []cpbootstrap.Runner
}

func (r *walletRPC) Mount(build cpbootstrap.ServiceBuilder, interceptors ...connect.Interceptor) error {
	return r.Handle(build(connect.WithInterceptors(interceptors...)))
}

func (r *walletRPC) Handle(path string, handler http.Handler) error {
	r.mux.Handle(path, handler)
	return nil
}

func (r *walletRPC) Add(runner cpbootstrap.Runner) { r.runners = append(r.runners, runner) }

func (*walletRPC) Verify(_ context.Context, token, _ string, _ time.Time) (*cpsession.Claims, error) {
	account := uuid.MustParse(founder)
	if token == "other" {
		account = uuid.MustParse(submission)
	}
	return &cpsession.Claims{Account: cpsession.AccountID(account), Linked: token != "guest"}, nil
}

func walletClient(t *testing.T, clock cptime.Clock, config shop.WalletConfig, service *wallet.Service) shopv1connect.WalletServiceClient {
	t.Helper()
	rpc := &walletRPC{}
	props := cpbootstrap.Props{RPC: rpc, Sessions: rpc, Runners: rpc}
	require.NoError(t, shop.MountWallet(props, clock, config, service))
	ts := httptest.NewServer(&rpc.mux)
	t.Cleanup(ts.Close)
	return shopv1connect.NewWalletServiceClient(ts.Client(), ts.URL)
}

func asWalletBuyer[T any](token string, message *T) *connect.Request[T] {
	r := connect.NewRequest(message)
	r.Header().Set(cpconnect.SessionHeader, token)
	return r
}

func TestWalletOnlyCatalogIsPublicAndPauseBlocksWrites(t *testing.T) {
	clock := cptime.NewFixedClock(time.Now())
	art, err := cosmetics.NewCatalog([]cosmetics.Offer{{
		ProductID: "frame.orbit", PriceID: "price_testOrbit", Amount: 299, Currency: "eur",
		Items: []cosmetics.Item{{ItemID: "frame.orbit", Slot: cosmetics.Frame}},
	}})
	require.NoError(t, err)
	service := wallet.New(clock, art, nil, nil, nil)
	client := walletClient(t, clock, shop.WalletConfig{Enabled: true}, service)
	ctx := t.Context()
	catalog, err := client.GetWalletCatalog(ctx, connect.NewRequest(&shopv1.GetWalletCatalogRequest{}))
	require.NoError(t, err)
	assert.True(t, catalog.Msg.GetEnabled())
	assert.Equal(t, uint32(4), catalog.Msg.GetReferenceUnitCents())
	require.Len(t, catalog.Msg.GetPacks(), 5)
	for i, pack := range wallet.Packs() {
		assert.Equal(t, pack.Quantity, catalog.Msg.GetPacks()[i].GetQuantity())
		assert.Equal(t, pack.Cents, catalog.Msg.GetPacks()[i].GetCents())
	}
	costs := make(map[string]uint32)
	for _, o := range catalog.Msg.GetOffers() {
		costs[o.GetSku()] = o.GetCost()
	}
	assert.Equal(t, map[string]uint32{"freeze": 5, "repair": 15, "flag.week": 125, "flag.month": 350, "flag.year": 3000, "frame.orbit": 75}, costs)
	for token, code := range map[string]connect.Code{"": connect.CodeUnauthenticated, "guest": connect.CodePermissionDenied} {
		_, err = client.GetMyStreakRepair(ctx, asWalletBuyer(token, &shopv1.GetMyStreakRepairRequest{}))
		assert.Equal(t, code, connect.CodeOf(err))
		_, err = client.GetMyWallet(ctx, asWalletBuyer(token, &shopv1.GetMyWalletRequest{}))
		assert.Equal(t, code, connect.CodeOf(err))
		_, err = client.CreateTopUp(ctx, asWalletBuyer(token, &shopv1.CreateTopUpRequest{}))
		assert.Equal(t, code, connect.CodeOf(err))
		_, err = client.GetMyTopUp(ctx, asWalletBuyer(token, &shopv1.GetMyTopUpRequest{}))
		assert.Equal(t, code, connect.CodeOf(err))
		_, err = client.SpendShekels(ctx, asWalletBuyer(token, &shopv1.SpendShekelsRequest{}))
		assert.Equal(t, code, connect.CodeOf(err))
		_, err = client.GetMySpend(ctx, asWalletBuyer(token, &shopv1.GetMySpendRequest{}))
		assert.Equal(t, code, connect.CodeOf(err))
	}
	for _, existing := range []*wallet.Service{nil, service} {
		paused := walletClient(t, clock, shop.WalletConfig{}, existing)
		off, err := paused.GetWalletCatalog(ctx, connect.NewRequest(&shopv1.GetWalletCatalogRequest{}))
		require.NoError(t, err)
		assert.False(t, off.Msg.GetEnabled())
		assert.Empty(t, off.Msg.GetPacks())
		assert.Empty(t, off.Msg.GetOffers())
		_, err = paused.CreateTopUp(ctx, asWalletBuyer("buyer", &shopv1.CreateTopUpRequest{}))
		assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
		_, err = paused.SpendShekels(ctx, asWalletBuyer("buyer", &shopv1.SpendShekelsRequest{}))
		assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	}
}

func TestTheCatalogTellsASaleAsFactsUntilItsEnd(t *testing.T) {
	from := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	until := from.Add(72 * time.Hour)
	clock := cptime.NewFixedClock(from)
	sale, err := packsale.Snapshot{Name: packsale.BlackFriday, PercentOff: 50, From: from, Until: until}.Restore()
	require.NoError(t, err)
	rule, err := margins.Snapshot{FixedCents: 26, PercentBasisPoints: 565, VATPercent: 27, MinimumCents: 50}.Restore()
	require.NoError(t, err)
	pricing, err := wallet.NewPricing(sale, rule)
	require.NoError(t, err)
	service := wallet.New(clock, cosmetics.Catalog{}, nil, nil, nil).WithPricing(pricing)
	client := walletClient(t, clock, shop.WalletConfig{Enabled: true}, service)

	catalog, err := client.GetWalletCatalog(t.Context(), connect.NewRequest(&shopv1.GetWalletCatalogRequest{}))
	require.NoError(t, err)
	assert.Equal(t, shopv1.ShekelSaleName_SHEKEL_SALE_NAME_BLACK_FRIDAY, catalog.Msg.GetSale().GetName())
	assert.Equal(t, uint32(50), catalog.Msg.GetSale().GetPercentOff())
	assert.Equal(t, until, catalog.Msg.GetSale().GetEndsAt().AsTime())
	assert.Equal(t, uint32(4), catalog.Msg.GetReferenceUnitCents(), "the comparison stays the list's")
	assert.Equal(t, uint32(25), catalog.Msg.GetSmallestTopUp())
	for i, list := range wallet.Packs() {
		pack := catalog.Msg.GetPacks()[i]
		assert.Equal(t, list.Cents/2, pack.GetCents())
		assert.Equal(t, list.Cents, pack.GetListCents())
	}

	clock.Advance(72 * time.Hour)
	after, err := client.GetWalletCatalog(t.Context(), connect.NewRequest(&shopv1.GetWalletCatalogRequest{}))
	require.NoError(t, err)
	assert.Nil(t, after.Msg.Sale)
	assert.Equal(t, uint32(15), after.Msg.GetSmallestTopUp())
	assert.Equal(t, uint32(200), after.Msg.GetPacks()[0].GetCents())
	assert.Nil(t, after.Msg.GetPacks()[0].ListCents)
}

type walletProvider struct {
	paid atomic.Bool
	live bool
}

func (p *walletProvider) OpenTopUp(_ context.Context, o wallet.TopUp) (checkouts.Page, error) {
	if o.LiveMode != p.live || (p.live && o.TaxCode == "") {
		return checkouts.Page{}, wallet.ErrMismatch
	}
	return checkouts.Page{Session: "cs_test_one", URL: "https://checkout.invalid/one"}, nil
}

func (p *walletProvider) TopUpResult(_ context.Context, o wallet.TopUp) (wallet.Result, error) {
	if !p.paid.Load() {
		return wallet.Result{State: wallet.Pending, URL: "https://checkout.invalid/one"}, nil
	}
	return wallet.Result{State: wallet.Paid, Intent: "pi_test_one", PaidAt: o.AgreedAt, LiveMode: proto.Bool(p.live)}, nil
}

type delayedFlag struct{}

func (delayedFlag) BrokenStreak(context.Context, orders.AccountID) (wallet.BrokenStreak, error) {
	return wallet.BrokenStreak{}, nil
}

func (delayedFlag) Preflight(_ context.Context, d wallet.Delivery) ([]orders.Target, func(), error) {
	return []orders.Target{d.Target}, func() {}, nil
}

func (delayedFlag) Deliver(context.Context, wallet.Delivery) (bool, error) {
	return false, errors.New("waiting for confirmation")
}

func (delayedFlag) TakeBack(context.Context, wallet.Delivery) error { return nil }

func TestWalletRPCResumesTheBuyersPageAndReadsSignedBalanceAndPendingSpendAfterPause(t *testing.T) {
	t.Run("sandbox", func(t *testing.T) { testWalletRPC(t, false) })
	t.Run("live", func(t *testing.T) { testWalletRPC(t, true) })
}

func testWalletRPC(t *testing.T, live bool) {
	t.Helper()
	ctx := t.Context()
	clock := cptime.NewFixedClock(time.Now().UTC())
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	store := postgres_wallet.New(db).InMode(live)
	direct := shop.Config{
		Stripe:    shop.StripeConfig{SecretKey: "rk_live_test", WebhookSecret: "whsec_example"},
		Cosmetics: shop.CosmeticsConfig{LiveMode: true},
	}
	needed, err := shop.NeedsWallet(direct, ctx, store)
	require.NoError(t, err)
	assert.False(t, needed, "a direct-only store must skip wallet mode checks and workers")
	provider := &walletProvider{live: live}
	config := shop.WalletConfig{Enabled: true, LiveMode: live}
	if live {
		config.TaxCode = "txcd_12345678"
	}
	service := wallet.New(clock, cosmetics.Catalog{LiveMode: live}, store, provider, delayedFlag{}).
		InMode(live).WithTaxCode(config.TaxCode)
	client := walletClient(t, clock, config, service)
	catalog, err := client.GetWalletCatalog(ctx, connect.NewRequest(&shopv1.GetWalletCatalogRequest{}))
	require.NoError(t, err)
	assert.Equal(t, live, catalog.Msg.GetLiveMode())
	assert.False(t, catalog.Msg.GetTopUpsPaused())
	operation := uuid.NewString()
	start := &shopv1.CreateTopUpRequest{Quantity: 3000, ExpectedCents: 6000, OperationId: operation, Source: "mail:example", LiveMode: live}
	_, err = client.CreateTopUp(ctx, asWalletBuyer("buyer", start))
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	start.StartsNow = true
	start.LiveMode = !live
	_, err = client.CreateTopUp(ctx, asWalletBuyer("buyer", start))
	require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	start.LiveMode = live
	page, err := client.CreateTopUp(ctx, asWalletBuyer("buyer", start))
	require.NoError(t, err)
	assert.Equal(t, live, page.Msg.GetLiveMode())
	assert.Equal(t, "private, no-store", page.Header().Get("Cache-Control"))
	assert.Equal(t, "https://checkout.invalid/one", page.Msg.GetUrl())
	assert.Equal(t, shopv1.WalletState_WALLET_STATE_PENDING, page.Msg.GetState())
	assert.Zero(t, page.Msg.GetBalance())
	assert.Zero(t, page.Msg.GetRefundedCents())
	assert.Zero(t, page.Msg.GetRevokedShekels())
	start.OperationId = uuid.NewString()
	second, err := client.CreateTopUp(ctx, asWalletBuyer("buyer", start))
	require.NoError(t, err)
	assert.Equal(t, page.Msg.GetId(), second.Msg.GetId())
	assert.Equal(t, start.GetOperationId(), second.Msg.GetOperationId())
	ref := &shopv1.GetMyTopUpRequest{Id: page.Msg.GetId()}
	config.PauseTopUps = true
	client = walletClient(t, clock, config, service)
	catalog, err = client.GetWalletCatalog(ctx, connect.NewRequest(&shopv1.GetWalletCatalogRequest{}))
	require.NoError(t, err)
	assert.True(t, catalog.Msg.GetEnabled())
	assert.True(t, catalog.Msg.GetTopUpsPaused())
	assert.Equal(t, live, catalog.Msg.GetLiveMode())
	assert.NotEmpty(t, catalog.Msg.GetOffers())
	_, err = client.CreateTopUp(ctx, asWalletBuyer("buyer", start))
	require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	provider.paid.Store(true)
	_, err = client.GetMyTopUp(ctx, asWalletBuyer("other", ref))
	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	paid, err := client.GetMyTopUp(ctx, asWalletBuyer("buyer", ref))
	require.NoError(t, err)
	assert.Equal(t, live, paid.Msg.GetLiveMode())
	assert.Equal(t, shopv1.WalletState_WALLET_STATE_PAID, paid.Msg.GetState())
	assert.Empty(t, paid.Msg.GetUrl())
	assert.Equal(t, operation, paid.Msg.GetOperationId())
	assert.Equal(t, int64(3000), paid.Msg.GetBalance())

	clock.Advance(time.Minute)
	purchase := &shopv1.SpendShekelsRequest{
		OperationId: uuid.NewString(), Sku: "flag.year", ExpectedShekels: 3000, LiveMode: live,
		Target: &shopv1.SpendShekelsRequest_SubmissionId{SubmissionId: submission},
	}
	_, err = client.SpendShekels(ctx, asWalletBuyer("buyer", purchase))
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	purchase.StartsNow = true
	purchase.LiveMode = !live
	_, err = client.SpendShekels(ctx, asWalletBuyer("buyer", purchase))
	require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	purchase.LiveMode = live
	spent, err := client.SpendShekels(ctx, asWalletBuyer("buyer", purchase))
	require.NoError(t, err)
	assert.Equal(t, live, spent.Msg.GetLiveMode())
	assert.Equal(t, shopv1.WalletState_WALLET_STATE_PROCESSING, spent.Msg.GetState())
	assert.Equal(t, submission, spent.Msg.GetSubmissionId())
	assert.Zero(t, spent.Msg.GetBalance())
	purchase.Target = &shopv1.SpendShekelsRequest_Flag{Flag: "pl"}
	_, err = client.SpendShekels(ctx, asWalletBuyer("buyer", purchase))
	assert.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))

	wrong := shop.Config{}
	if !live {
		direct, wrong = wrong, direct
	}
	_, err = shop.NeedsWallet(wrong, ctx, store.InMode(!live))
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	needed, err = shop.NeedsWallet(direct, ctx, store)
	require.NoError(t, err)
	require.True(t, needed)
	recovery := wallet.New(clock, cosmetics.Catalog{LiveMode: live}, store, provider, delayedFlag{}).InMode(live)
	paused := walletClient(t, clock, shop.WalletConfig{}, recovery)
	off, err := paused.GetWalletCatalog(ctx, connect.NewRequest(&shopv1.GetWalletCatalogRequest{}))
	require.NoError(t, err)
	assert.False(t, off.Msg.GetEnabled())
	assert.Equal(t, live, off.Msg.GetLiveMode())
	assert.Empty(t, off.Msg.GetOffers())
	check := &shopv1.GetMySpendRequest{OperationId: purchase.GetOperationId()}
	_, err = paused.GetMySpend(ctx, asWalletBuyer("other", check))
	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	read, err := paused.GetMySpend(ctx, asWalletBuyer("buyer", check))
	require.NoError(t, err)
	assert.True(t, proto.Equal(spent.Msg, read.Msg))
	matched, err := recovery.Reverse(ctx, wallet.Reversal{Intent: "pi_test_one", At: clock.Now(), Cents: 101})
	require.NoError(t, err)
	require.True(t, matched)
	partial, err := paused.GetMyTopUp(ctx, asWalletBuyer("buyer", ref))
	require.NoError(t, err)
	assert.Equal(t, live, partial.Msg.GetLiveMode())
	assert.Equal(t, shopv1.WalletState_WALLET_STATE_PAID, partial.Msg.GetState())
	assert.Equal(t, uint32(6000), partial.Msg.GetCents())
	assert.Equal(t, uint32(3000), partial.Msg.GetQuantity())
	assert.Equal(t, uint32(101), partial.Msg.GetRefundedCents())
	assert.Equal(t, uint32(50), partial.Msg.GetRevokedShekels())
	activity, err := paused.GetMyWallet(ctx, asWalletBuyer("buyer", &shopv1.GetMyWalletRequest{}))
	require.NoError(t, err)
	assert.Equal(t, live, activity.Msg.GetLiveMode())
	require.Len(t, activity.Msg.GetActivity(), 2)
	funding := activity.Msg.GetActivity()[1]
	assert.Equal(t, int64(2950), funding.GetDelta())
	assert.Equal(t, uint32(5899), funding.GetCents())
	assert.Equal(t, uint32(101), funding.GetRefundedCents())
	assert.Equal(t, uint32(50), funding.GetRevokedShekels())

	matched, err = recovery.Reverse(ctx, wallet.Reversal{Intent: "pi_test_one", At: clock.Now()})
	require.NoError(t, err)
	require.True(t, matched)
	mine, err := paused.GetMyWallet(ctx, asWalletBuyer("buyer", &shopv1.GetMyWalletRequest{}))
	require.NoError(t, err)
	assert.Equal(t, int64(-3000), mine.Msg.GetBalance())
	require.Len(t, mine.Msg.GetActivity(), 2)
	assert.Equal(t, int64(-3000), mine.Msg.GetActivity()[0].GetDelta())
	assert.Equal(t, purchase.GetOperationId(), mine.Msg.GetActivity()[0].GetOperationId())
	assert.Equal(t, shopv1.WalletState_WALLET_STATE_REVERSED, mine.Msg.GetActivity()[1].GetState())
	reversed, err := paused.GetMyTopUp(ctx, asWalletBuyer("buyer", ref))
	require.NoError(t, err)
	assert.Equal(t, shopv1.WalletState_WALLET_STATE_REVERSED, reversed.Msg.GetState())
	assert.Equal(t, uint32(6000), reversed.Msg.GetRefundedCents())
	assert.Equal(t, uint32(3000), reversed.Msg.GetRevokedShekels())
}
