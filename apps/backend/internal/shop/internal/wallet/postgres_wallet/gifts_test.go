package postgres_wallet_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics/postgres_cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func TestWalletGiftFundsOnePurchaseWithoutPayment(t *testing.T) {
	f := setupLive(t)
	ctx := t.Context()
	db := f.db.On(ctx)
	items := []cosmetics.Item{
		{Slot: cosmetics.Frame, ItemID: "frame.void"},
		{Slot: cosmetics.EmotePack, ItemID: "emotes.void"},
		{Slot: cosmetics.Effect, ItemID: "effect.void"},
	}
	catalog, err := cosmetics.NewCatalog([]cosmetics.Offer{{
		ProductID: "pack.void", WalletOnly: true, Amount: 500, Currency: "eur", Items: items,
	}})
	require.NoError(t, err)
	catalog.LiveMode, catalog.WalletEnabled = true, true
	f.catalog = catalog
	f.Service = f.restart()
	const grant = `INSERT INTO wallet_gifts(account_id,livemode,gift_key,delta,reason,recorded_at)
		VALUES ($1,true,'pack-launch',125,'Launch gift',$2)
		ON CONFLICT (account_id,gift_key) DO NOTHING`
	at := f.clock.Now()
	var id wallet.ID
	require.NoError(t, db.QueryRowContext(ctx, grant+" RETURNING id", f.buyer.String(), at).Scan(&id))
	f.balance(t, 125)
	has, err := f.store.HasOrders(ctx)
	require.NoError(t, err)
	require.True(t, has)
	require.NoError(t, f.store.CheckMode(ctx, true))
	sandbox := f.store.InMode(false)
	require.ErrorIs(t, sandbox.CheckMode(ctx, false), wallet.ErrUnavailable)
	balance, err := sandbox.Balance(ctx, f.buyer)
	require.NoError(t, err)
	require.Zero(t, balance)
	activity, err := sandbox.Activity(ctx, f.buyer)
	require.NoError(t, err)
	require.Empty(t, activity)
	other := orders.AccountID(uuid.New())
	balance, err = f.Balance(ctx, other)
	require.NoError(t, err)
	require.Zero(t, balance)
	activity, err = f.Activity(ctx, other)
	require.NoError(t, err)
	require.Empty(t, activity)

	// No order to reconcile, no extension to a paid streak repair window.
	last, err := f.store.LastCredit(ctx, f.buyer, at.Add(-time.Hour), at.Add(time.Hour))
	require.NoError(t, err)
	require.Zero(t, last)
	activity, err = f.Activity(ctx, f.buyer)
	require.NoError(t, err)
	require.Len(t, activity, 1)
	gift := activity[0]
	require.True(t, gift.At.Equal(at))
	require.Equal(t, wallet.Activity{
		ID: id, RequestID: string(id), SKU: "wallet.gift", Delta: 125,
		State: wallet.Delivered, At: gift.At,
	}, gift)
	_, err = f.Spend(ctx, f.purchase(gift.SKU, 125))
	require.ErrorIs(t, err, wallet.ErrUnavailable)

	f.clock.Advance(time.Minute)
	receipt, err := f.Spend(ctx, f.purchase("pack.void", 125))
	require.NoError(t, err)
	require.Equal(t, wallet.Delivered, receipt.State)
	collection := postgres_cosmetics.New(f.db).InMode(true)
	for _, item := range items {
		require.NoError(t, collection.Equip(ctx, f.buyer, item.Slot, item.ItemID))
	}
	// Replaying the grant after a purchase must never replenish the balance.
	_, err = db.ExecContext(ctx, grant, f.buyer.String(), f.clock.Now())
	require.NoError(t, err)
	f.balance(t, 0)
	activity, err = f.Activity(ctx, f.buyer)
	require.NoError(t, err)
	require.Len(t, activity, 2)
	require.Equal(t, receipt.ID, activity[0].ID)
	require.Equal(t, gift, activity[1])
}

func TestWalletGiftRequiresImmutableAuditDetails(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	db := f.db.On(ctx)
	const grant = `INSERT INTO wallet_gifts(account_id,livemode,gift_key,delta,reason)
		VALUES ($1,false,$2,$3,$4)`
	_, err := db.ExecContext(ctx, grant, f.buyer.String(), " ", 125, "Launch gift")
	require.ErrorContains(t, err, "wallet_gifts_gift_key_check")
	_, err = db.ExecContext(ctx, grant, f.buyer.String(), "launch", 0, "Launch gift")
	require.ErrorContains(t, err, "wallet_gifts_delta_check")
	_, err = db.ExecContext(ctx, grant, f.buyer.String(), "launch", 125, " ")
	require.ErrorContains(t, err, "wallet_gifts_reason_check")
	_, err = db.ExecContext(ctx, grant, f.buyer.String(), "launch", 125, "Launch gift")
	require.NoError(t, err)
	for _, q := range []string{"UPDATE wallet_gifts SET delta=1", "DELETE FROM wallet_gifts"} {
		_, err := db.ExecContext(ctx, q)
		require.ErrorContains(t, err, "Cannot change wallet")
	}
	f.balance(t, 125)
	require.ErrorContains(t, f.db.MigrateTo(ctx, migrations.FS, 20261222164430), "Cannot discard Shekel gifts")
}
