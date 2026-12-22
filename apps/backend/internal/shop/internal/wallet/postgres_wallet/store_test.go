package postgres_wallet_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet/postgres_wallet"
)

var server cppgtest.Server

func TestMain(m *testing.M) { server.Run(m) }

var errLost = errors.New("connection lost")

type gateway struct {
	openErr error
	onOpen  func(wallet.TopUp)
	result  wallet.Result
	refund  func(string, payments.IntentID) ([]wallet.Refund, error)
}

func (g *gateway) OpenTopUp(_ context.Context, o wallet.TopUp) (checkouts.Page, error) {
	if g.onOpen != nil {
		g.onOpen(o)
	}
	return checkouts.Page{Session: checkouts.SessionID("cs_" + strings.ReplaceAll(string(o.ID), "-", "")), URL: "https://checkout.invalid/page"}, g.openErr
}

func (g *gateway) TopUpResult(context.Context, wallet.TopUp) (wallet.Result, error) {
	return g.result, nil
}

func (g *gateway) TopUpRefund(_ context.Context, charge string, intent payments.IntentID) ([]wallet.Refund, error) {
	return g.refund(charge, intent)
}

type grants struct {
	loss      wallet.BrokenStreak
	preflight func()
	alias     orders.Target
	attempts  []wallet.Delivery
	revoked   []wallet.Delivery
	refused   bool
	err       error
}

func (g *grants) BrokenStreak(context.Context, orders.AccountID) (wallet.BrokenStreak, error) {
	return g.loss, nil
}

func (g *grants) Preflight(_ context.Context, d wallet.Delivery) ([]orders.Target, func(), error) {
	if g.preflight != nil {
		g.preflight()
	}
	return []orders.Target{d.Target, g.alias}, func() {}, nil
}

func (g *grants) Deliver(_ context.Context, d wallet.Delivery) (bool, error) {
	g.attempts = append(g.attempts, d)
	return g.refused, g.err
}

func (g *grants) TakeBack(_ context.Context, d wallet.Delivery) error {
	g.revoked = append(g.revoked, d)
	return g.err
}

type fixture struct {
	*wallet.Service
	db      *cppg.Postgres
	store   postgres_wallet.Store
	gateway *gateway
	grants  *grants
	buyer   orders.AccountID
	clock   *cptime.FixedClock
	catalog cosmetics.Catalog
	taxCode string
}

func setup(t *testing.T) fixture {
	t.Helper()
	catalog, err := cosmetics.NewCatalog([]cosmetics.Offer{
		{ProductID: "pack.pl", PriceID: "price_PL", Amount: 500, Currency: "eur", Items: []cosmetics.Item{
			{Slot: cosmetics.Frame, ItemID: "frame.pl"}, {Slot: cosmetics.EmotePack, ItemID: "emotes.pl"}, {Slot: cosmetics.Effect, ItemID: "effect.pl"},
		}},
		{ProductID: "frame.pl", PriceID: "price_frame", Amount: 299, Currency: "eur", Items: []cosmetics.Item{{Slot: cosmetics.Frame, ItemID: "frame.pl"}}},
		{ProductID: "emotes.rivals", PriceID: "price_emote", Amount: 199, Currency: "eur", Items: []cosmetics.Item{{Slot: cosmetics.EmotePack, ItemID: "emotes.rivals"}}},
	})
	require.NoError(t, err)
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	f := fixture{
		db: db, store: postgres_wallet.New(db), gateway: &gateway{result: wallet.Result{State: wallet.Pending, URL: "https://checkout.invalid/page"}},
		grants: &grants{}, buyer: orders.AccountID(uuid.New()), clock: cptime.NewFixedClock(time.Now().UTC().Truncate(time.Second)), catalog: catalog,
	}
	f.Service = f.restart()
	return f
}

func (f fixture) restart() *wallet.Service {
	return wallet.New(f.clock, f.catalog, f.store, f.gateway, f.grants).InMode(f.catalog.LiveMode).WithTaxCode(f.taxCode)
}

func setupLive(t *testing.T) fixture {
	t.Helper()
	f := setup(t)
	f.catalog.LiveMode = true
	f.store = f.store.InMode(true)
	f.taxCode = "txcd_12345678"
	f.Service = f.restart()
	return f
}

func (f fixture) checkout(t *testing.T, quantity uint32) wallet.Checkout {
	t.Helper()
	q, err := wallet.Price(quantity)
	require.NoError(t, err)
	return wallet.Checkout{Buyer: f.buyer, RequestID: uuid.NewString(), Quote: q, StartsNow: true}
}

func (f fixture) open(t *testing.T, quantity uint32) wallet.TopUp {
	t.Helper()
	page, err := f.Create(t.Context(), f.checkout(t, quantity))
	require.NoError(t, err)
	require.NotEmpty(t, page.URL)
	return page.Order
}

func (f fixture) paid() wallet.Result {
	live := f.LiveMode()
	return wallet.Result{
		State: wallet.Paid, Intent: payments.IntentID("pi_" + strings.ReplaceAll(uuid.NewString(), "-", "")),
		PaidAt: f.clock.Now(), LiveMode: &live,
	}
}

func (f fixture) fund(t *testing.T, quantity uint32) wallet.TopUp {
	t.Helper()
	o := f.open(t, quantity)
	f.gateway.result = f.paid()
	paid, err := f.Order(t.Context(), f.buyer, o.ID)
	require.NoError(t, err)
	require.Equal(t, wallet.Paid, paid.State)
	return paid
}

func (f fixture) balance(t *testing.T, want int64) {
	t.Helper()
	balance, err := f.Balance(t.Context(), f.buyer)
	require.NoError(t, err)
	require.Equal(t, want, balance)
}

func (f fixture) purchase(sku string, cost uint32) wallet.Purchase {
	return wallet.Purchase{Buyer: f.buyer, RequestID: uuid.NewString(), SKU: sku, Cost: cost, StartsNow: true}
}

func TestSandboxWalletRetainsImmutableTermsAndRejectsLiveHistory(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	has, err := f.store.HasOrders(ctx)
	require.NoError(t, err)
	require.False(t, has)
	require.NoError(t, f.store.CheckMode(ctx, false))
	require.ErrorIs(t, f.store.CheckMode(ctx, true), wallet.ErrUnavailable)
	f.fund(t, 350)
	f.balance(t, 350)
	has, err = f.store.HasOrders(ctx)
	require.NoError(t, err)
	require.True(t, has)
	db := f.db.On(ctx)
	for _, q := range []string{
		"UPDATE wallet_orders SET quantity=500", "UPDATE wallet_orders SET livemode=true",
		"UPDATE wallet_orders SET tax_code='txcd_12345678'", "DELETE FROM wallet_entries", "UPDATE wallet_entries SET delta=1",
	} {
		_, err := db.ExecContext(ctx, q)
		require.ErrorContains(t, err, "Cannot change wallet")
	}
	f.balance(t, 350)
	_, err = db.ExecContext(ctx, `INSERT INTO payments(id,account_id,plan,target_kind,target,agreed_at,intent,amount,currency,state,paid_at,decided_at,livemode)
		VALUES ('cs_week',$1,'week','flag','fr',now(),'pi_legacy',400,'eur','paid',now(),now(),true)`, f.buyer.String())
	require.NoError(t, err)
	require.ErrorIs(t, f.store.CheckMode(ctx, false), wallet.ErrUnavailable)
	require.ErrorContains(t, f.db.MigrateTo(ctx, migrations.FS, 20261212230406), "Cannot remove Shekel orders")
}
