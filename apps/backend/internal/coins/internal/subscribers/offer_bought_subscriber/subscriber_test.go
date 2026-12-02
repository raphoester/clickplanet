package offer_bought_subscriber_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers/offer_bought_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

type delivering struct {
	asked []purchases.Grant
}

func (d *delivering) Execute(_ context.Context, grant purchases.Grant) error {
	d.asked = append(d.asked, grant)
	return nil
}

const (
	ada      = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	purchase = "5f0e6a3c-2b1d-4c7e-9a8f-1e2d3c4b5a69"
)

func TestAPurchaseToldIsDeliveredInTheCoinsWords(t *testing.T) {
	useCase := &delivering{}
	subscriber := offer_bought_subscriber.New(useCase)

	require.NoError(t, subscriber.Handle(t.Context(), &coinsv1.OfferBought{PurchaseId: purchase, AccountId: ada, Offer: &coinsv1.Offer{
		Item: &coinsv1.Offer_Charges{Charges: &coinsv1.Charges{Kind: planetv1.BonusKind_BONUS_KIND_TRAP, Quantity: 2}}, Price: 100,
	}}))
	require.NoError(t, subscriber.Handle(t.Context(), &coinsv1.OfferBought{PurchaseId: purchase, AccountId: ada, Offer: &coinsv1.Offer{
		Item: &coinsv1.Offer_StreakFreezes{StreakFreezes: &coinsv1.StreakFreezes{Quantity: 1}}, Price: 100,
	}}))

	id, account := purchases.ID(uuid.MustParse(purchase)), wallets.AccountID(uuid.MustParse(ada))
	assert.Equal(t, []purchases.Grant{
		{Purchase: id, Account: account, Item: "trap", Quantity: 2},
		{Purchase: id, Account: account, Item: offers.StreakFreeze, Quantity: 1},
	}, useCase.asked)
}

func TestAPurchaseThisBuildCannotReadIsAnError(t *testing.T) {
	useCase := &delivering{}
	subscriber := offer_bought_subscriber.New(useCase)

	require.ErrorIs(t, subscriber.Handle(t.Context(), &coinsv1.OfferBought{PurchaseId: "nope", AccountId: ada}),
		offer_bought_subscriber.ErrInvalidPurchase)
	require.ErrorIs(t, subscriber.Handle(t.Context(), &coinsv1.OfferBought{PurchaseId: purchase, AccountId: ada}),
		offers.ErrNoItem)
	assert.Empty(t, useCase.asked)
}
