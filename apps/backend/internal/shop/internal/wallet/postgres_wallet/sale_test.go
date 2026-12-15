package postgres_wallet_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/margins"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/packsale"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func onSale(t *testing.T, f fixture, percentOff uint32) (*wallet.Service, time.Time) {
	t.Helper()
	ends := f.clock.Now().Add(time.Hour)
	sale, err := packsale.Snapshot{Name: packsale.BlackFriday, PercentOff: percentOff, From: f.clock.Now(), Until: ends}.Restore()
	require.NoError(t, err)
	rule, err := margins.Snapshot{FixedCents: 26, PercentBasisPoints: 565, VATPercent: 27, MinimumCents: 50}.Restore()
	require.NoError(t, err)
	pricing, err := wallet.NewPricing(sale, rule)
	require.NoError(t, err)
	return f.restart().WithPricing(pricing), ends
}

func TestATopUpAgreedOnSaleKeepsItsListPriceAndSettlesAfterTheEnd(t *testing.T) {
	f := setup(t)
	service, ends := onSale(t, f, 30)
	ctx := t.Context()

	listed := f.checkout(t, 350)
	_, err := service.Create(ctx, listed)
	require.ErrorIs(t, err, wallet.ErrUnavailable, "the list price is no pack during the sale")

	cut := wallet.Checkout{Buyer: f.buyer, RequestID: uuid.NewString(), Quote: wallet.Quote{Quantity: 350, Cents: 686}, StartsNow: true}
	page, err := service.Create(ctx, cut)
	require.NoError(t, err)
	require.NotEmpty(t, page.URL)
	assert.Equal(t, uint32(980), page.Order.ListCents)
	assert.Equal(t, uint32(30), page.Order.PercentOff)
	kept, err := f.store.Order(ctx, page.Order.ID)
	require.NoError(t, err)
	assert.Equal(t, wallet.Quote{Quantity: 350, Cents: 686}, kept.Quote)
	assert.Equal(t, uint32(980), kept.ListCents)
	assert.Equal(t, uint32(30), kept.PercentOff)

	_, err = f.db.On(ctx).ExecContext(ctx, "UPDATE wallet_orders SET sale_percent_off=10")
	require.ErrorContains(t, err, "Cannot change wallet")

	f.clock.Advance(ends.Sub(f.clock.Now()))
	stale := wallet.Checkout{Buyer: f.buyer, RequestID: uuid.NewString(), Quote: wallet.Quote{Quantity: 125, Cents: 280}, StartsNow: true}
	_, err = service.Create(ctx, stale)
	require.ErrorIs(t, err, wallet.ErrUnavailable, "a tab that still shows the sale is refused")

	f.gateway.result = f.paid()
	paid, err := service.Order(ctx, f.buyer, page.Order.ID)
	require.NoError(t, err)
	assert.Equal(t, wallet.Paid, paid.State)
	assert.Equal(t, uint32(686), paid.Quote.Cents)
	f.balance(t, 350)

	require.ErrorContains(t, f.db.MigrateTo(ctx, migrations.FS, 20261214064949), "Cannot remove the sale terms")
}

func TestASaleShortfallBuysEnoughShekelsToReachTheFloor(t *testing.T) {
	f := setup(t)
	service, _ := onSale(t, f, 50)
	ctx := t.Context()

	tooSmall := wallet.Checkout{Buyer: f.buyer, RequestID: uuid.NewString(), SKU: "freeze", Quote: wallet.Quote{Quantity: 15, Cents: 30}, StartsNow: true}
	_, err := service.Create(ctx, tooSmall)
	require.ErrorIs(t, err, wallet.ErrUnavailable)

	floor := wallet.Checkout{Buyer: f.buyer, RequestID: uuid.NewString(), SKU: "freeze", Quote: wallet.Quote{Quantity: 25, Cents: 50}, StartsNow: true}
	page, err := service.Create(ctx, floor)
	require.NoError(t, err)
	assert.Equal(t, uint32(50), page.Order.Quote.Cents)
	assert.Equal(t, uint32(50), page.Order.PercentOff)
	assert.Equal(t, uint32(100), page.Order.ListCents)
}
