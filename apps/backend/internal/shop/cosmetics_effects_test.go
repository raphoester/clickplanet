package shop_test

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/equip_cosmetic_handler"
)

const beforeEffects = 20261212211551

func polandBeforeEffects() cosmetics.Offer {
	return cosmetics.Offer{
		ProductID: "pack.pl", PriceID: "price_testPack", Amount: 400, Currency: "eur", Country: "pl",
		Items: []cosmetics.Item{{Slot: cosmetics.Frame, ItemID: "frame.pl"}, {Slot: cosmetics.EmotePack, ItemID: "emotes.pl"}},
	}
}

func TestCosmeticEffectsKeepTheOriginalReceiptAndChangeOnlyTheChosenSlot(t *testing.T) {
	ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), founder))
	c := collectionInMode(t, true)
	require.NoError(t, c.db.MigrateTo(ctx, migrations.FS, beforeEffects))
	pl := c.priorOrder(t, polandBeforeEffects(), cosmetics.Paid)
	require.NoError(t, c.store.Equip(ctx, pl.Buyer, cosmetics.Frame, "frame.pl"))
	require.NoError(t, c.store.Equip(ctx, pl.Buyer, cosmetics.EmotePack, "emotes.pl"))
	worn := c.mine(t).GetWorn()
	require.Len(t, worn, 2)
	charges := c.report(t, pl.PaidAt)
	require.NoError(t, c.db.Migrate(ctx, migrations.FS))
	require.Equal(t, pl, c.order(t, pl.ID))
	require.True(t, proto.Equal(charges, c.report(t, pl.PaidAt)))
	require.Len(t, c.mine(t).GetOwned(), 3)
	_, err := c.sales.Create(ctx, c.checkout)
	require.ErrorIs(t, err, cosmetics.ErrOwned)
	require.Empty(t, c.pages.opened)

	h := equip_cosmetic_handler.EquipCosmeticHandler{Collection: c.store}
	equip := func(id string, allowed bool) {
		t.Helper()
		_, err := h.EquipCosmetic(ctx, connect.NewRequest(&shopv1.EquipCosmeticRequest{
			Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_EFFECT, ItemId: id,
		}))
		if allowed {
			require.NoError(t, err)
		} else {
			require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
		}
	}
	checkWorn := func(want ...*shopv1.CosmeticItem) {
		t.Helper()
		require.ElementsMatch(t, want, c.mine(t).GetWorn())
		public := c.worn(t)
		require.Len(t, public, 1)
		require.ElementsMatch(t, want, public[0].GetItems())
	}
	checkWorn(worn...)
	equip("effect.pl", true)
	equip("effect.pl", true)
	equip("frame.pl", false)
	equip("effect.pw", false)
	checkWorn(append(worn, &shopv1.CosmeticItem{Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_EFFECT, ItemId: "effect.pl"})...)
	equip("", true)
	checkWorn(worn...)

	c.checkout.Product = "pack.pw"
	pw := c.open(t)
	require.NoError(t, c.store.Apply(ctx, pw, cosmetics.Result{State: cosmetics.Paid, Intent: "pi_pw", PaidAt: c.clock.Now(), LiveMode: &pw.LiveMode}))
	checkWorn(worn...)
	equip("effect.pl", true)
	equip("effect.pw", true)
	palau := &shopv1.CosmeticItem{Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_EFFECT, ItemId: "effect.pw"}
	checkWorn(append(worn, palau)...)
	require.NoError(t, c.off().Reverse(ctx, pl.Intent, c.clock.Now()))
	require.NoError(t, c.off().Reverse(ctx, pl.Intent, c.clock.Now()))
	checkWorn(palau)
	require.Len(t, c.mine(t).GetOwned(), 3)
	require.ErrorContains(t, c.db.MigrateTo(ctx, migrations.FS, beforeEffects), "Cannot remove effects")
}

func TestCosmeticEffectsReserveWithTheOldPackUntilFailure(t *testing.T) {
	ctx := t.Context()
	c := newCollection(t)
	require.NoError(t, c.db.MigrateTo(ctx, migrations.FS, beforeEffects))
	o := c.priorOrder(t, polandBeforeEffects(), cosmetics.Pending)
	before := c.mine(t)
	require.NoError(t, c.db.Migrate(ctx, migrations.FS))
	require.True(t, proto.Equal(before, c.mine(t)))
	require.ErrorIs(t, c.store.Equip(ctx, o.Buyer, cosmetics.Effect, "effect.pl"), cosmetics.ErrNotOwned)
	_, err := c.sales.Create(ctx, c.checkout)
	require.ErrorIs(t, err, cosmetics.ErrReserved)
	require.Empty(t, c.pages.opened)

	c.pages.result = cosmetics.Result{State: cosmetics.Failed, Intent: "pi_declined"}
	require.NoError(t, c.off().Confirm(ctx, cosmetics.Notice{Order: o.ID, Session: o.Session}))
	require.Empty(t, c.mine(t).GetOwned())
	retry := c.open(t)
	require.NotEqual(t, o.ID, retry.ID)
	require.Len(t, retry.Offer.Items, 3)
	require.Len(t, c.mine(t).GetPendingOrders(), 1)
}
