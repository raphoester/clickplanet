package shop_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

func (c collection) giftPoland(ctx context.Context) error {
	buyer := c.checkout.Buyer.String()
	return c.db.InTx(ctx, func(ctx context.Context) error {
		db := c.db.On(ctx)
		if _, err := db.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, buyer); err != nil {
			return fmt.Errorf("lock collection: %w", err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO cosmetic_gifts(account_id, product_id, reason)
			VALUES ($1, 'pack.pl', 'test gift')`, buyer); err != nil {
			return fmt.Errorf("record gift: %w", err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO cosmetic_items(account_id, gift_product_id, item_id, slot) VALUES
			($1, 'pack.pl', 'frame.pl', 'frame'),
			($1, 'pack.pl', 'emotes.pl', 'emote_pack'),
			($1, 'pack.pl', 'effect.pl', 'effect')`, buyer); err != nil {
			return fmt.Errorf("grant gift: %w", err)
		}
		return nil
	})
}

func TestCosmeticGiftGrantsThePackWithoutAnOrder(t *testing.T) {
	ctx := t.Context()
	c := collectionInMode(t, true)
	buyer := c.checkout.Buyer
	before := c.report(t, c.clock.Now())
	require.NoError(t, c.giftPoland(ctx))
	want := []*shopv1.CosmeticItem{
		{ItemId: "effect.pl", Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_EFFECT},
		{ItemId: "emotes.pl", Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_EMOTE_PACK},
		{ItemId: "frame.pl", Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_FRAME},
	}
	mine := c.mine(t)
	require.Equal(t, want, mine.GetOwned())
	require.Empty(t, mine.GetPendingOrders())
	c.requireFrame(t, "")
	require.NoError(t, c.store.Equip(ctx, buyer, cosmetics.Frame, "frame.pl"))
	require.NoError(t, c.store.Equip(ctx, buyer, cosmetics.EmotePack, "emotes.pl"))
	require.NoError(t, c.store.Equip(ctx, buyer, cosmetics.Effect, "effect.pl"))
	require.ElementsMatch(t, want, c.mine(t).GetWorn())
	worn := c.worn(t)
	require.Len(t, worn, 1)
	require.Equal(t, buyer.String(), worn[0].GetAccountId())
	require.ElementsMatch(t, want, worn[0].GetItems())

	other := orders.AccountID(uuid.New())
	theirs, err := c.inventory.Mine(ctx, other)
	require.NoError(t, err)
	require.Empty(t, theirs.GetOwned())
	require.ErrorIs(t, c.store.Equip(ctx, other, cosmetics.Frame, "frame.pl"), cosmetics.ErrNotOwned)
	require.NoError(t, c.store.Equip(ctx, buyer, cosmetics.Frame, ""))
	require.ElementsMatch(t, want[:2], c.mine(t).GetWorn())
	worn = c.worn(t)
	require.Len(t, worn, 1)
	require.ElementsMatch(t, want[:2], worn[0].GetItems())
	require.Equal(t, want, c.mine(t).GetOwned())

	_, err = c.sales.Create(ctx, c.checkout)
	require.ErrorIs(t, err, cosmetics.ErrOwned)
	c.checkout.Product, c.checkout.Amount = "frame.pl", 299
	_, err = c.sales.Create(ctx, c.checkout)
	require.ErrorIs(t, err, cosmetics.ErrOwned)
	require.Empty(t, c.pages.opened)
	var count int
	require.NoError(t, c.db.On(ctx).QueryRowContext(ctx, `SELECT count(*) FROM cosmetic_orders`).Scan(&count))
	require.Zero(t, count)
	due, err := c.store.Due(ctx, c.clock.Now().Add(24*time.Hour))
	require.NoError(t, err)
	require.Empty(t, due)
	require.True(t, proto.Equal(before, c.report(t, c.clock.Now())))
	require.ErrorContains(t, c.db.MigrateTo(ctx, migrations.FS, 20261212222037), "Cannot remove cosmetic gifts")
}

func TestCosmeticGiftCannotReplaceAReservationOrPaidItem(t *testing.T) {
	ctx := t.Context()
	c := newCollection(t)
	c.checkout.Product = "frame.pl"
	o := c.open(t)
	require.ErrorContains(t, c.giftPoland(ctx), "cosmetic_items_pkey")
	require.Empty(t, c.mine(t).GetOwned())
	require.Len(t, c.mine(t).GetPendingOrders(), 1)
	require.ErrorIs(t, c.store.Equip(ctx, o.Buyer, cosmetics.Frame, "frame.pl"), cosmetics.ErrNotOwned)

	require.NoError(t, c.store.Apply(ctx, o, cosmetics.Result{
		State: cosmetics.Paid, Intent: "pi_frame", PaidAt: c.clock.Now(), LiveMode: &o.LiveMode,
	}))
	require.ErrorContains(t, c.giftPoland(ctx), "cosmetic_items_pkey")
	require.Len(t, c.mine(t).GetOwned(), 1)
	require.NoError(t, c.sales.Reverse(ctx, "pi_frame", c.clock.Now()))
	require.NoError(t, c.giftPoland(ctx))
	require.NoError(t, c.sales.Reverse(ctx, "pi_frame", c.clock.Now()))
	require.Len(t, c.mine(t).GetOwned(), 3)
}

func TestCosmeticGiftItemsRequireExactlyOneSourceOnTheSameAccount(t *testing.T) {
	ctx := t.Context()
	c := newCollection(t)
	require.NoError(t, c.giftPoland(ctx))
	c.checkout.Product = "frame.orbit"
	o := c.open(t)
	db := c.db.On(ctx)
	_, err := db.ExecContext(ctx, `UPDATE cosmetic_items SET gift_product_id=NULL WHERE item_id='frame.pl'`)
	require.ErrorContains(t, err, "cosmetic_items_one_source")
	_, err = db.ExecContext(ctx, `UPDATE cosmetic_items SET order_id=$1 WHERE item_id='frame.pl'`, o.ID)
	require.ErrorContains(t, err, "cosmetic_items_one_source")
	_, err = db.ExecContext(ctx, `UPDATE cosmetic_items SET account_id=$1 WHERE item_id='frame.pl'`, uuid.NewString())
	require.ErrorContains(t, err, "cosmetic_items_gift_fk")
	mine := c.mine(t)
	require.Len(t, mine.GetOwned(), 3)
	require.Len(t, mine.GetPendingOrders(), 1)
}
