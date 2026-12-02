package bonus_bought_subscriber_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers/bonus_bought_subscriber"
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

	require.NoError(t, bonus_bought_subscriber.New(useCase).Handle(t.Context(), &coinsv1.BonusBought{
		PurchaseId: purchase, AccountId: ada, Kind: planetv1.BonusKind_BONUS_KIND_TRAP, Quantity: 2,
	}))

	assert.Equal(t, []purchases.Grant{{
		Purchase: purchases.ID(uuid.MustParse(purchase)), Account: wallets.AccountID(uuid.MustParse(ada)), Kind: "trap",
		Quantity: 2,
	}}, useCase.asked)
}

func TestAPurchaseThisBuildCannotReadIsAnError(t *testing.T) {
	useCase := &delivering{}
	subscriber := bonus_bought_subscriber.New(useCase)

	require.ErrorIs(t, subscriber.Handle(t.Context(), &coinsv1.BonusBought{PurchaseId: "nope", AccountId: ada}),
		bonus_bought_subscriber.ErrInvalidPurchase)
	require.ErrorIs(t, subscriber.Handle(t.Context(), &coinsv1.BonusBought{PurchaseId: purchase, AccountId: ada, Kind: 99}),
		bonus_bought_subscriber.ErrUnknownKind)
	assert.Empty(t, useCase.asked)
}
