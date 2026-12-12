package wallet_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func TestPriceRoundsUpOnceWithinEachTier(t *testing.T) {
	require.Equal(t, []wallet.Quote{
		{Quantity: 50, Cents: 200},
		{Quantity: 250, Cents: 950},
		{Quantity: 500, Cents: 1800},
		{Quantity: 1000, Cents: 3400},
		{Quantity: 1875, Cents: 6000},
	}, wallet.Packs())
	for _, q := range []uint32{0, 1, 5, 10, 14, 16, 1876, 1880, math.MaxUint32} {
		_, err := wallet.Price(q)
		require.ErrorIs(t, err, wallet.ErrInvalid)
	}
	for q, cents := range map[uint32]uint32{
		15: 60, 45: 180, 50: 200, 55: 219, 75: 294, 125: 482, 245: 932, 250: 950, 255: 967,
		500: 1800, 505: 1816, 1000: 3400, 1005: 3415, 1870: 5986, 1875: 6000,
	} {
		price, err := wallet.Price(q)
		require.NoError(t, err)
		require.Equal(t, wallet.Quote{Quantity: q, Cents: cents}, price)
	}
}

func TestShortfallAllowsExactlyTheSmallestValidQuantity(t *testing.T) {
	q := wallet.Quote{Quantity: 15, Cents: 60}
	require.True(t, q.Covers(5, 0))
	require.True(t, q.Covers(75, 61))
	require.False(t, q.Covers(75, 59))
	require.False(t, q.Covers(75, 75))
	require.False(t, q.Covers(75, math.MinInt64))
	require.True(t, (wallet.Quote{Quantity: 80}).Covers(75, -1))
}
