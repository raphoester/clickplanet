package shop_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/equip_cosmetic_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_cosmetic_order_handler/order_query"
)

const beforeFrames = 20261212194503

func oldPoland() cosmetics.Offer {
	return cosmetics.Offer{
		ProductID: "pack.pl", PriceID: "price_oldPack", Amount: 499, Currency: "eur", Country: "pl",
		Items: []cosmetics.Item{
			{Slot: cosmetics.Nameplate, ItemID: "nameplate.pl"},
			{Slot: cosmetics.Frame, ItemID: "frame.pl"},
			{Slot: cosmetics.EmotePack, ItemID: "emotes.pl"},
		},
	}
}

// Seed the old schema without validating historical offers against today's catalog.
func (c collection) priorOrder(t *testing.T, offer cosmetics.Offer, state cosmetics.State) cosmetics.Order {
	t.Helper()
	ctx := t.Context()
	o, err := c.store.Reserve(ctx, cosmetics.Order{
		ID: cosmetics.OrderID(uuid.NewString()), Buyer: c.checkout.Buyer, Offer: offer,
		LiveMode: c.checkout.LiveMode, AgreedAt: c.clock.Now(), State: cosmetics.Pending,
	})
	require.NoError(t, err)
	o.Session = checkouts.SessionID("cs_" + o.ID)
	require.NoError(t, c.store.Bind(ctx, o.ID, o.Session, c.clock.Now()))
	if state != cosmetics.Pending {
		result := cosmetics.Result{State: state, Intent: payments.IntentID("pi_" + o.ID)}
		if state == cosmetics.Paid {
			result.LiveMode, result.PaidAt = &o.LiveMode, c.clock.Now()
		}
		require.NoError(t, c.store.Apply(ctx, o, result))
	}
	return c.order(t, o.ID)
}

func (c collection) requireFrame(t *testing.T, id string) {
	t.Helper()
	mine, public := c.mine(t).GetWorn(), c.worn(t)
	if id == "" {
		require.Empty(t, mine)
		require.Empty(t, public)
		return
	}
	require.Equal(t, []*shopv1.CosmeticItem{{ItemId: id, Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_FRAME}}, mine)
	require.Len(t, public, 1)
	require.Equal(t, mine, public[0].GetItems())
}

func TestCosmeticFramesMigrateWornChoicesAndKeepOneSlotForOlderClients(t *testing.T) {
	for _, choice := range []struct {
		plate, frame cosmetics.ItemID
		want         string
	}{
		{"nameplate.solar", "", "nameplate.solar"},
		{"nameplate.pl", "", "frame.pl"},
		{"nameplate.solar", "frame.pl", "frame.pl"},
		{"nameplate.pl", "frame.orbit", "frame.orbit"},
	} {
		t.Run(string(choice.plate)+"/"+string(choice.frame), func(t *testing.T) {
			ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), founder))
			c := newCollection(t)
			require.NoError(t, c.db.MigrateTo(ctx, migrations.FS, beforeFrames))
			pack := c.priorOrder(t, oldPoland(), cosmetics.Paid)
			solar := c.priorOrder(t, cosmetics.Offer{
				ProductID: "nameplate.solar", PriceID: "price_solar", Amount: 299, Currency: "eur",
				Items: []cosmetics.Item{{Slot: cosmetics.Nameplate, ItemID: "nameplate.solar"}},
			}, cosmetics.Paid)
			c.priorOrder(t, cosmetics.Offer{
				ProductID: "frame.orbit", PriceID: "price_orbit", Amount: 299, Currency: "eur",
				Items: []cosmetics.Item{{Slot: cosmetics.Frame, ItemID: "frame.orbit"}},
			}, cosmetics.Paid)
			require.NoError(t, c.store.Equip(ctx, pack.Buyer, cosmetics.Nameplate, choice.plate))
			require.NoError(t, c.store.Equip(ctx, pack.Buyer, cosmetics.Frame, choice.frame))

			require.NoError(t, c.db.Migrate(ctx, migrations.FS))
			require.Equal(t, pack, c.order(t, pack.ID))
			require.Equal(t, solar, c.order(t, solar.ID))
			require.Len(t, c.mine(t).GetOwned(), 5)
			c.requireFrame(t, choice.want)

			h := equip_cosmetic_handler.EquipCosmeticHandler{Collection: c.store}
			equip := func(slot shopv1.CosmeticSlot, id, want string) {
				t.Helper()
				_, err := h.EquipCosmetic(ctx, connect.NewRequest(&shopv1.EquipCosmeticRequest{Slot: slot, ItemId: id}))
				require.NoError(t, err)
				c.requireFrame(t, want)
			}
			equip(shopv1.CosmeticSlot_COSMETIC_SLOT_NAMEPLATE, "nameplate.solar", "nameplate.solar")
			equip(shopv1.CosmeticSlot_COSMETIC_SLOT_FRAME, "frame.orbit", "frame.orbit")
			equip(shopv1.CosmeticSlot_COSMETIC_SLOT_NAMEPLATE, "", "")
			equip(shopv1.CosmeticSlot_COSMETIC_SLOT_NAMEPLATE, "nameplate.pl", "frame.pl")
			equip(shopv1.CosmeticSlot_COSMETIC_SLOT_FRAME, "", "")

			require.NoError(t, c.db.MigrateTo(ctx, migrations.FS, beforeFrames))
			require.Len(t, c.mine(t).GetOwned(), 5)
			require.NoError(t, c.db.Migrate(ctx, migrations.FS))
			require.Len(t, c.mine(t).GetOwned(), 5)
		})
	}
}

func TestCosmeticFramesKeepAPolandPlateFromADifferentOrder(t *testing.T) {
	c := newCollection(t)
	ctx := t.Context()
	require.NoError(t, c.db.MigrateTo(ctx, migrations.FS, beforeFrames))
	plate, frame := oldPoland(), oldPoland()
	plate.ProductID, plate.Items = "nameplate.pl", plate.Items[:1]
	frame.ProductID, frame.Items = "frame.pl", frame.Items[1:2]
	p := c.priorOrder(t, plate, cosmetics.Paid)
	f := c.priorOrder(t, frame, cosmetics.Paid)
	require.NoError(t, c.store.Equip(ctx, p.Buyer, cosmetics.Nameplate, "nameplate.pl"))

	require.NoError(t, c.db.Migrate(ctx, migrations.FS))
	require.Len(t, c.mine(t).GetOwned(), 2)
	require.NoError(t, c.off().Reverse(ctx, f.Intent, c.clock.Now()))
	c.requireFrame(t, "nameplate.pl")
}

func TestCosmeticFramesRecoverOldPolandAtItsOriginalTermsAndRevokeOnlyItsGrants(t *testing.T) {
	for _, state := range []cosmetics.State{cosmetics.Pending, cosmetics.Processing} {
		t.Run(string(state), func(t *testing.T) {
			c := collectionInMode(t, true)
			ctx := t.Context()
			require.NoError(t, c.db.MigrateTo(ctx, migrations.FS, beforeFrames))
			o := c.priorOrder(t, oldPoland(), state)
			orders := order_query.PostgresQuery{DB: c.db}
			before, err := orders.Mine(ctx, o.Buyer, o.ID)
			require.NoError(t, err)
			require.Equal(t, uint32(499), before.GetOffer().GetAmount())
			require.Len(t, before.GetOffer().GetItems(), 3)
			require.Equal(t, shopv1.CosmeticSlot_COSMETIC_SLOT_NAMEPLATE, before.GetOffer().GetItems()[0].GetSlot())

			require.NoError(t, c.db.Migrate(ctx, migrations.FS))
			require.Equal(t, o, c.order(t, o.ID))
			mine := c.mine(t)
			require.Empty(t, mine.GetOwned())
			require.Len(t, mine.GetPendingOrders(), 1)
			require.True(t, proto.Equal(before, mine.GetPendingOrders()[0]))
			_, err = c.sales.Create(ctx, c.checkout)
			require.ErrorIs(t, err, cosmetics.ErrReserved)
			require.Empty(t, c.pages.opened)

			c.clock.Advance(3 * time.Minute)
			intent := payments.IntentID("pi_" + o.ID)
			c.pages.result = cosmetics.Result{State: cosmetics.Paid, Intent: intent, LiveMode: &o.LiveMode, PaidAt: c.clock.Now()}
			require.NoError(t, c.off().Recover(ctx))
			after, err := orders.Mine(ctx, o.Buyer, o.ID)
			require.NoError(t, err)
			require.Equal(t, shopv1.CosmeticOrderState_COSMETIC_ORDER_STATE_PAID, after.GetState())
			require.True(t, proto.Equal(before.GetOffer(), after.GetOffer()))
			require.ElementsMatch(t, []*shopv1.CosmeticItem{
				{ItemId: "frame.pl", Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_FRAME},
				{ItemId: "emotes.pl", Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_EMOTE_PACK},
				{ItemId: "effect.pl", Slot: shopv1.CosmeticSlot_COSMETIC_SLOT_EFFECT},
			}, c.mine(t).GetOwned())
			require.NoError(t, c.store.Equip(ctx, o.Buyer, cosmetics.Frame, "frame.pl"))
			c.requireFrame(t, "frame.pl")
			require.NoError(t, c.off().Reverse(ctx, intent, c.clock.Now()))
			require.Empty(t, c.mine(t).GetOwned())
			c.requireFrame(t, "")
			replacement := c.open(t)
			require.Equal(t, uint32(500), replacement.Offer.Amount)
			require.NoError(t, c.off().Reverse(ctx, intent, c.clock.Now()))
			require.Len(t, c.mine(t).GetPendingOrders(), 1)
		})
	}
}
