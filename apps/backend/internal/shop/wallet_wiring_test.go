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
	ctx := t.Context()
	testDB := server.CreateDatabase(t)
	db := testDB.OpenSchema(t, "shop", migrations.FS)
	buyer, err := orders.ParseAccountID(founder)
	require.NoError(t, err)
	// Fund the fixture entirely through a simulated provider before starting the module.
	provider := &walletProvider{}
	funding := wallet.New(cptime.SystemClock{}, cosmetics.Catalog{}, postgres_wallet.New(db), provider, nil)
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
	config := shop.Config{
		Database: testDB.ConfigFor("shop"), Redis: cpredistest.StartServer(t).Config(),
		Wallet: shop.WalletConfig{Enabled: true},
		Stripe: shop.StripeConfig{SecretKey: "rk_test_example", WebhookSecret: "whsec_example", ReturnURL: "http://localhost/play"},
	}
	require.NoError(t, config.Validate())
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
	purchase := &shopv1.SpendShekelsRequest{OperationId: uuid.NewString(), Sku: "freeze", ExpectedShekels: 5, StartsNow: true}
	var receipt string
	for range 2 {
		res, err := client.SpendShekels(ctx, asWalletBuyer("buyer", purchase))
		require.NoError(t, err)
		require.Equal(t, shopv1.WalletState_WALLET_STATE_DELIVERED, res.Msg.GetState())
		assert.Equal(t, int64(45), res.Msg.GetBalance())
		receipt = res.Msg.GetId()
	}
	require.Len(t, grants, 1)
	grant := <-grants
	assert.Equal(t, founder, grant.GetAccountId())
	assert.Equal(t, "shekels:"+receipt, grant.GetGrantId())
	assert.EqualValues(t, 1, grant.GetFreezes())
}
