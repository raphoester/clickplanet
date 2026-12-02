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

	assert.Equal(t, offers.Offer{Kind: "bomb", Quantity: 1, Price: 50}, read[4])
	assert.Len(t, read, len(offers.Seeded()))
	for i, offer := range read.Snapshot() {
		assert.True(t, proto.Equal(offers.Seeded()[i], offer), "%v", offer)
	}
}

func TestEveryKindOfChargeIsAnOfferOnSale(t *testing.T) {
	for number := range planetv1.BonusKind_name {
		if number == int32(planetv1.BonusKind_BONUS_KIND_UNSPECIFIED) {
			continue
		}
		kind, known := offers.KindOf(planetv1.BonusKind(number))
		require.True(t, known)
		assert.Equal(t, planetv1.BonusKind(number), kind.Theirs())
	}
}

func TestAnOfferOfNoKindNoQuantityNoPriceOrSoldTwiceCannotBeSold(t *testing.T) {
	_, err := offers.OffersOf([]*coinsv1.BonusOffer{
		{Kind: planetv1.BonusKind_BONUS_KIND_UNSPECIFIED, Quantity: 1, Price: 5},
		{Kind: planetv1.BonusKind_BONUS_KIND_BOMB, Quantity: 0, Price: 5},
		{Kind: planetv1.BonusKind_BONUS_KIND_MINE, Quantity: 2, Price: 0},
		{Kind: planetv1.BonusKind_BONUS_KIND_MINE, Quantity: 2, Price: 9},
	})

	require.ErrorIs(t, err, offers.ErrInvalidOffers)
	assert.Contains(t, err.Error(), "bonuses[0].kind is BONUS_KIND_UNSPECIFIED")
	assert.Contains(t, err.Error(), "bonuses[1].quantity is 0")
	assert.Contains(t, err.Error(), "bonuses[2].price is 0")
	assert.Contains(t, err.Error(), "bonuses[3] sells 2 mine again")
}

func TestAnOfferIsSoldAtThePriceOnSaleOfAKindUnlocked(t *testing.T) {
	onSale := offers.Offers{{Kind: "bomb", Quantity: 1, Price: 50}, {Kind: "mine", Quantity: 2, Price: 100}}

	unlocked := []offers.Kind{"refill", "bomb"}

	sold, err := onSale.Sold(offers.Offer{Kind: "bomb", Quantity: 1, Price: 50}, unlocked)
	require.NoError(t, err)
	assert.Equal(t, onSale[0], sold)

	_, err = onSale.Sold(offers.Offer{Kind: "bomb", Quantity: 1, Price: 40}, unlocked)
	require.ErrorIs(t, err, offers.ErrNotOnSale, "a price the page read before a change")
	_, err = onSale.Sold(offers.Offer{Kind: "bomb", Quantity: 3, Price: 50}, unlocked)
	require.ErrorIs(t, err, offers.ErrNotOnSale)
	_, err = onSale.Sold(offers.Offer{Kind: "mine", Quantity: 2, Price: 100}, unlocked)
	require.ErrorIs(t, err, offers.ErrLocked)
}
