package flagtime_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var (
	now     = time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	ada     = wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	request = purchases.RequestID(uuid.MustParse("6c1f0d2e-3b4a-4c5d-8e9f-0a1b2c3d4e5f"))
	month   = flagtime.Offer{Period: flagtime.Month, Price: 960}
)

func rich(t *testing.T) wallets.Wallet {
	t.Helper()
	wallet, _, err := wallets.New(ada).Granted(wallets.EntryID(uuid.New()), 1000, wallets.Operator{}, "why", now)
	require.NoError(t, err)
	return wallet
}

func TestAPurchaseIsNamedApartFromABonusOne(t *testing.T) {
	assert.NotEqual(t, uuid.UUID(purchases.IDOf(ada, request)), uuid.UUID(flagtime.IDOf(ada, request)))
}

func TestBoughtTakesThePriceAndTellsThePeriod(t *testing.T) {
	id := flagtime.IDOf(ada, request)
	bought, paid, debit, err := flagtime.Bought(id, month, rich(t), now)
	require.NoError(t, err)

	assert.Equal(t, uint64(40), paid.TakeSnapshot().Balance)
	assert.Equal(t, wallets.EntryID(id), debit.ID)
	assert.Equal(t, flagsv1.TimePeriod_TIME_PERIOD_MONTH, bought.Told().GetPeriod())
	assert.Equal(t, id.String(), bought.Told().GetPurchaseId())
	require.NoError(t, bought.Again(month))
	require.ErrorIs(t, bought.Again(flagtime.Offer{Period: flagtime.Week, Price: 384}), flagtime.ErrAnother)

	_, _, _, err = flagtime.Bought(id, flagtime.Offer{Period: flagtime.Year, Price: 5760}, rich(t), now)
	require.ErrorIs(t, err, wallets.ErrTooFew)
}

func TestHeldOnceOrRefusedOnceAndPaidBack(t *testing.T) {
	bought, paid, _, err := flagtime.Bought(flagtime.IDOf(ada, request), month, rich(t), now)
	require.NoError(t, err)

	held, err := bought.Held()
	require.NoError(t, err)
	assert.Equal(t, flagtime.Snapshot{
		ID: flagtime.IDOf(ada, request), Account: ada, Offer: month, BoughtAt: now, Delivered: true,
	}, held.TakeSnapshot())
	_, err = held.Held()
	require.ErrorIs(t, err, flagtime.ErrDelivered)

	refused, back, entry, err := bought.Refused(paid, now)
	require.NoError(t, err)
	assert.True(t, refused.TakeSnapshot().Refunded)
	assert.Equal(t, uint64(1000), back.TakeSnapshot().Balance)
	assert.Equal(t, int64(960), entry.Coins)
	_, _, _, err = refused.Refused(back, now)
	require.ErrorIs(t, err, flagtime.ErrDelivered)
}
