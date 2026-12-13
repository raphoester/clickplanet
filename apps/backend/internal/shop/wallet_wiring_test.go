package shop_test

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1/progressionv1connect"
	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis/cpredistest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet/postgres_wallet"
)

type walletDialer struct{ *httptest.Server }

func (d walletDialer) Dial() (connect.HTTPClient, string, error) {
	return d.Client(), d.URL, nil
}

func TestWalletModuleDeliversAFreezeThroughProgressionOnce(t *testing.T) {
	t.Run("sandbox", func(t *testing.T) { testWalletModule(t, false) })
	t.Run("live funding paused", func(t *testing.T) { testWalletModule(t, true) })
}

func testWalletModule(t *testing.T, live bool) {
	t.Helper()
	ctx := t.Context()
	testDB := server.CreateDatabase(t)
	db := testDB.OpenSchema(t, "shop", migrations.FS)
	buyer, err := orders.ParseAccountID(founder)
	require.NoError(t, err)
	config := shop.Config{
		Database: testDB.ConfigFor("shop"), Redis: cpredistest.StartServer(t).Config(),
		Wallet: shop.WalletConfig{Enabled: true, LiveMode: live, PauseTopUps: live},
		Stripe: shop.StripeConfig{SecretKey: "rk_test_example", WebhookSecret: "whsec_example", ReturnURL: "http://localhost/play"},
	}
	if live {
		config.Wallet.TaxCode = "txcd_12345678"
		config.Cosmetics.LiveMode = true
		config.Stripe.SecretKey, config.Stripe.ReturnURL = "rk_live_example", "https://game.example/play"
	}
	require.NoError(t, config.Validate())
	// Fund the fixture entirely through a simulated provider before starting the module.
	provider := &walletProvider{live: live}
	funding := wallet.New(cptime.SystemClock{}, cosmetics.Catalog{LiveMode: live}, postgres_wallet.New(db).InMode(live), provider, nil).
		InMode(live).WithTaxCode(config.Wallet.TaxCode)
	page, err := funding.Create(ctx, wallet.Checkout{
		Buyer: buyer, RequestID: uuid.NewString(), Quote: wallet.Packs()[0], StartsNow: true,
	})
	require.NoError(t, err)
	provider.paid.Store(true)
	order, err := funding.Order(ctx, buyer, page.Order.ID)
	require.NoError(t, err)
	require.Equal(t, wallet.Paid, order.State)

	grants := make(chan *progressionv1.InternalGrantFreezesRequest, 2)
	progress := httptest.NewServer(connect.NewUnaryHandler(progressionv1connect.InternalServiceGrantFreezesProcedure,
		func(_ context.Context, req *connect.Request[progressionv1.InternalGrantFreezesRequest]) (*connect.Response[progressionv1.InternalGrantFreezesResponse], error) {
			grants <- req.Msg
			return connect.NewResponse(&progressionv1.InternalGrantFreezesResponse{Kept: 1}), nil
		}))
	t.Cleanup(progress.Close)
	public, private := &walletRPC{}, &walletRPC{}
	require.NoError(t, shop.NewModule(config).DiSequence(ctx, cpbootstrap.Props{
		Logger: slog.New(slog.DiscardHandler), Metrics: prometheus.NewRegistry(),
		RPC: public, Sessions: public, Runners: public, AdminRPC: private, AdminHTTP: private,
		InternalRPC: private, Internal: walletDialer{progress},
	}))
	running(t, public.runners...)
	ts := httptest.NewServer(&public.mux)
	t.Cleanup(ts.Close)
	plans, err := shopv1connect.NewShopServiceClient(ts.Client(), ts.URL).
		ListPlans(ctx, connect.NewRequest(&shopv1.ListPlansRequest{}))
	require.NoError(t, err)
	assert.Empty(t, plans.Msg.GetPlans(), "older clients format each listed plan as a cash price")
	client := shopv1connect.NewWalletServiceClient(ts.Client(), ts.URL)
	catalog, err := client.GetWalletCatalog(ctx, connect.NewRequest(&shopv1.GetWalletCatalogRequest{}))
	require.NoError(t, err)
	assert.True(t, catalog.Msg.GetEnabled())
	assert.Equal(t, live, catalog.Msg.GetLiveMode())
	assert.Equal(t, config.Wallet.PauseTopUps, catalog.Msg.GetTopUpsPaused())
	purchase := &shopv1.SpendShekelsRequest{
		OperationId: uuid.NewString(), Sku: "freeze", ExpectedShekels: 5, StartsNow: true, LiveMode: live,
	}
	var receipt string
	for range 2 {
		res, err := client.SpendShekels(ctx, asWalletBuyer("buyer", purchase))
		require.NoError(t, err)
		require.Equal(t, shopv1.WalletState_WALLET_STATE_DELIVERED, res.Msg.GetState())
		assert.Equal(t, live, res.Msg.GetLiveMode())
		assert.Equal(t, int64(45), res.Msg.GetBalance())
		receipt = res.Msg.GetId()
	}
	require.Len(t, grants, 1)
	grant := <-grants
	assert.Equal(t, founder, grant.GetAccountId())
	assert.Equal(t, "shekels:"+receipt, grant.GetGrantId())
	assert.EqualValues(t, 1, grant.GetFreezes())
}
