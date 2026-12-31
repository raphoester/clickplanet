package offers_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
)

func TestOffersAreReadAsTheDocumentListsThem(t *testing.T) {
	read, err := offers.OffersOf(offers.Seeded())
	require.NoError(t, err)

	assert.Equal(t, offers.Offer{Item: "bomb", Quantity: 1, Price: 50}, read[4])
	assert.Equal(t, offers.Offer{Item: offers.StreakFreeze, Quantity: 1, Price: 100}, read[9])
	require.Len(t, read, len(offers.Seeded()))
	for i, offer := range read.Snapshot() {
		assert.True(t, proto.Equal(offers.Seeded()[i], offer), "%v", offer)
	}
}

func TestEveryKindOfChargeIsAnItem(t *testing.T) {
	for number := range planetv1.BonusKind_name {
		if number == int32(planetv1.BonusKind_BONUS_KIND_UNSPECIFIED) {
			continue
		}
		item, known := offers.ChargeOf(planetv1.BonusKind(number))
		require.True(t, known)
		assert.True(t, item.Charge())
		assert.Equal(t, planetv1.BonusKind(number), item.Theirs())
	}
	assert.False(t, offers.StreakFreeze.Charge())
}

func TestEachStorageLevelNeedsTheUnderlyingUnlockAndItsOwnPrice(t *testing.T) {
	listed, err := offers.OffersOf(offers.Seeded())
	require.NoError(t, err)
	for _, offer := range []offers.Offer{
		{Item: offers.ShieldCapacity, Quantity: 1, Price: 150},
		{Item: offers.ShieldCapacity, Quantity: 2, Price: 300},
		{Item: offers.ShieldCapacity, Quantity: 3, Price: 600},
		{Item: offers.SpreadCapacity, Quantity: 1, Price: 300},
		{Item: offers.SpreadCapacity, Quantity: 2, Price: 600},
		{Item: offers.EncloseCapacity, Quantity: 1, Price: 300},
		{Item: offers.RefillCapacity, Quantity: 1, Price: 1500},
		{Item: offers.VirusCapacity, Quantity: 1, Price: 1200},
		{Item: offers.TrapCapacity, Quantity: 1, Price: 300},
		{Item: offers.BombCapacity, Quantity: 1, Price: 1200},
		{Item: offers.MineCapacity, Quantity: 1, Price: 300},
		{Item: offers.RallyCapacity, Quantity: 1, Price: 300},
	} {
		assert.True(t, offer.Item.Capacity())
		assert.False(t, offer.Item.Charge())
		kind, known := offers.ChargeOf(offer.Item.Theirs())
		require.True(t, known)
		assert.NotEqual(t, kind, offer.Item)
		_, err = listed.Sold(offer, nil)
		require.ErrorIs(t, err, offers.ErrLocked)
		_, err = listed.Sold(offer, []offers.Item{kind})
		require.NoError(t, err)
		offer.Price--
		_, err = listed.Sold(offer, []offers.Item{kind})
		require.ErrorIs(t, err, offers.ErrNotOnSale)
	}
}

func TestStorageOffersNameASupportedKindAndLevelOnce(t *testing.T) {
	storage := func(kind planetv1.BonusKind, level uint32) *coinsv1.Offer {
		return &coinsv1.Offer{Item: &coinsv1.Offer_Capacity{Capacity: &coinsv1.Capacity{Kind: kind, Level: level}}, Price: 150}
	}
	_, err := offers.OffersOf([]*coinsv1.Offer{
		storage(planetv1.BonusKind_BONUS_KIND_UNSPECIFIED, 1),
		storage(planetv1.BonusKind_BONUS_KIND_SHIELDS, 0),
		storage(planetv1.BonusKind_BONUS_KIND_SPREAD_CLICKS, 4),
		storage(planetv1.BonusKind_BONUS_KIND_SHIELDS, 2),
		storage(planetv1.BonusKind_BONUS_KIND_SHIELDS, 2),
	})
	require.ErrorIs(t, err, offers.ErrInvalidOffers)
	assert.Contains(t, err.Error(), "offers[0].capacity.kind")
	assert.Contains(t, err.Error(), "offers[1].capacity.level")
	assert.Contains(t, err.Error(), "offers[2].capacity.level")
	assert.Contains(t, err.Error(), "offers[4] sells 2 shield_capacity again")
}

func TestAnOfferOfNoItemNoQuantityNoPriceOrSoldTwiceCannotBeSold(t *testing.T) {
	charges := func(kind planetv1.BonusKind, quantity uint32) *coinsv1.Offer_Charges {
		return &coinsv1.Offer_Charges{Charges: &coinsv1.Charges{Kind: kind, Quantity: quantity}}
	}
	_, err := offers.OffersOf([]*coinsv1.Offer{
		{Item: charges(planetv1.BonusKind_BONUS_KIND_UNSPECIFIED, 1), Price: 5},
		{Item: charges(planetv1.BonusKind_BONUS_KIND_BOMB, 0), Price: 5},
		{Item: charges(planetv1.BonusKind_BONUS_KIND_MINE, 2), Price: 0},
		{Item: charges(planetv1.BonusKind_BONUS_KIND_MINE, 2), Price: 9},
		{Price: 9},
		{Item: &coinsv1.Offer_StreakFreezes{StreakFreezes: &coinsv1.StreakFreezes{}}, Price: 9},
	})

	require.ErrorIs(t, err, offers.ErrInvalidOffers)
	assert.Contains(t, err.Error(), "offers[0].charges.kind is BONUS_KIND_UNSPECIFIED")
	assert.Contains(t, err.Error(), "offers[1].charges.quantity is 0")
	assert.Contains(t, err.Error(), "offers[2].price is 0")
	assert.Contains(t, err.Error(), "offers[3] sells 2 mine again")
	assert.Contains(t, err.Error(), "an offer of no item: offers[4]")
	assert.Contains(t, err.Error(), "offers[5].streak_freezes.quantity is 0")
}

func TestAnOfferIsSoldAtThePriceOnSaleOfAKindUnlocked(t *testing.T) {
	onSale := offers.Offers{
		{Item: "bomb", Quantity: 1, Price: 50},
		{Item: "mine", Quantity: 2, Price: 100},
		{Item: offers.StreakFreeze, Quantity: 1, Price: 100},
	}
	unlocked := []offers.Item{"refill", "bomb"}

	sold, err := onSale.Sold(offers.Offer{Item: "bomb", Quantity: 1, Price: 50}, unlocked)
	require.NoError(t, err)
	assert.Equal(t, onSale[0], sold)
	_, err = onSale.Sold(onSale[2], unlocked)
	require.NoError(t, err, "a freeze needs no level")

	_, err = onSale.Sold(offers.Offer{Item: "bomb", Quantity: 1, Price: 40}, unlocked)
	require.ErrorIs(t, err, offers.ErrNotOnSale, "a price the page read before a change")
	_, err = onSale.Sold(offers.Offer{Item: "bomb", Quantity: 3, Price: 50}, unlocked)
	require.ErrorIs(t, err, offers.ErrNotOnSale)
	_, err = onSale.Sold(offers.Offer{Item: "mine", Quantity: 2, Price: 100}, unlocked)
	require.ErrorIs(t, err, offers.ErrLocked)
}
