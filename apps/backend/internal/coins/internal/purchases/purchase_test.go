package purchases_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var (
	ada     = wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	request = purchases.RequestID(uuid.MustParse("5f0e6a3c-2b1d-4c7e-9a8f-1e2d3c4b5a69"))
	at      = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	mines   = offers.Offer{Item: "mine", Quantity: 3, Price: 100}
)

func walletOf(balance uint64) wallets.Wallet {
	return wallets.Snapshot{Account: ada, Balance: balance}.Restore()
}

func TestAPurchaseIsNamedByItsBuyerAndItsRequest(t *testing.T) {
	first, again := purchases.IDOf(ada, request), purchases.IDOf(ada, request)
	assert.Equal(t, first, again)
	assert.NotEqual(t, purchases.IDOf(ada, request), purchases.IDOf(wallets.AccountID{15: 1}, request))
	assert.NotEqual(t, purchases.ID(request), purchases.IDOf(ada, request), "a request id never names a grant at planet")
}

func TestABuyPaysThePriceFromTheWalletUnderThePurchasesName(t *testing.T) {
	id := purchases.IDOf(ada, request)

	bought, paid, debit, err := purchases.Bought(id, mines, walletOf(120), at)
	require.NoError(t, err)

	assert.Equal(t, purchases.Snapshot{ID: id, Account: ada, Offer: mines, BoughtAt: at}, bought.TakeSnapshot())
	assert.Equal(t, uint64(20), paid.TakeSnapshot().Balance)
	assert.Equal(t, wallets.Entry{ID: wallets.EntryID(id), Account: ada, Coins: -100, Source: wallets.ForPurchase, At: at}, debit)
}

func TestABuyWithTooFewCoinsIsRefused(t *testing.T) {
	_, _, _, err := purchases.Bought(purchases.IDOf(ada, request), mines, walletOf(99), at)

	require.ErrorIs(t, err, wallets.ErrTooFew)
}

func TestARequestSentAgainForAnotherOfferIsRefused(t *testing.T) {
	bought, _, _, err := purchases.Bought(purchases.IDOf(ada, request), mines, walletOf(100), at)
	require.NoError(t, err)

	require.NoError(t, bought.Again(mines))
	require.ErrorIs(t, bought.Again(offers.Offer{Item: "bomb", Quantity: 1, Price: 100}), purchases.ErrAnother)
}

func TestAPurchaseKeptWholeIsDeliveredWithNoRefund(t *testing.T) {
	bought, paid, _, err := purchases.Bought(purchases.IDOf(ada, request), mines, walletOf(100), at)
	require.NoError(t, err)

	delivered, wallet, refunds, err := bought.Delivered(3, paid, at)
	require.NoError(t, err)

	assert.Empty(t, refunds)
	assert.Zero(t, wallet.TakeSnapshot().Balance)
	assert.True(t, delivered.TakeSnapshot().Delivered)
	assert.Equal(t, uint32(3), delivered.TakeSnapshot().Kept)
}

func TestAStoragePurchaseKeepsItsEntireTargetLevelOrRefundsInFull(t *testing.T) {
	upgrade := offers.Offer{Item: offers.ShieldCapacity, Quantity: 3, Price: 600}
	bought, paid, _, err := purchases.Bought(purchases.IDOf(ada, request), upgrade, walletOf(600), at)
	require.NoError(t, err)

	_, _, _, err = bought.Delivered(1, paid, at)
	require.ErrorIs(t, err, purchases.ErrPartialLevel)

	delivered, wallet, refunds, err := bought.Delivered(3, paid, at)
	require.NoError(t, err)
	assert.Empty(t, refunds)
	assert.Zero(t, wallet.TakeSnapshot().Balance)
	assert.Equal(t, uint32(3), delivered.TakeSnapshot().Kept)

	rejected, wallet, refunds, err := bought.Delivered(0, paid, at)
	require.NoError(t, err)
	require.Len(t, refunds, 1)
	assert.Equal(t, upgrade.Price, wallet.TakeSnapshot().Balance)
	assert.Equal(t, upgrade.Price, rejected.TakeSnapshot().Refunded)
}

func TestWhatTheHandDidNotKeepIsPaidBackRoundedUpForTheBuyer(t *testing.T) {
	id := purchases.IDOf(ada, request)
	bought, paid, _, err := purchases.Bought(id, mines, walletOf(100), at)
	require.NoError(t, err)

	delivered, wallet, refunds, err := bought.Delivered(1, paid, at.Add(time.Second))
	require.NoError(t, err)

	assert.Equal(t, uint64(67), delivered.TakeSnapshot().Refunded, "a third kept: 33 paid, 67 back")
	assert.Equal(t, uint64(67), wallet.TakeSnapshot().Balance)
	require.Len(t, refunds, 1)
	assert.Equal(t, int64(67), refunds[0].Coins)
	assert.Equal(t, wallets.FromRefund, refunds[0].Source)
	assert.NotEqual(t, wallets.EntryID(id), refunds[0].ID)
}

func TestNothingKeptPaysEverythingBack(t *testing.T) {
	bought, paid, _, err := purchases.Bought(purchases.IDOf(ada, request), mines, walletOf(100), at)
	require.NoError(t, err)

	_, wallet, _, err := bought.Delivered(0, paid, at)
	require.NoError(t, err)

	assert.Equal(t, uint64(100), wallet.TakeSnapshot().Balance)
}

func TestAPurchaseIsDeliveredOnce(t *testing.T) {
	bought, paid, _, err := purchases.Bought(purchases.IDOf(ada, request), mines, walletOf(100), at)
	require.NoError(t, err)
	delivered, wallet, _, err := bought.Delivered(0, paid, at)
	require.NoError(t, err)

	_, _, _, err = delivered.Delivered(0, wallet, at)
	require.ErrorIs(t, err, purchases.ErrDelivered)
	_, _, _, err = bought.Delivered(4, paid, at)
	require.ErrorIs(t, err, purchases.ErrKeptTooMany)
}
