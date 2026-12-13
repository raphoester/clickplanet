package wallet_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func TestPackSavingsAreExactAgainstTheSmallestPack(t *testing.T) {
	packs := wallet.Packs()
	require.Equal(t, []wallet.Quote{
		{Quantity: 50, Cents: 200},
		{Quantity: 125, Cents: 400},
		{Quantity: 350, Cents: 980},
		{Quantity: 1000, Cents: 2400},
		{Quantity: 3000, Cents: 6000},
	}, packs)
	for i, saving := range []uint32{0, 20, 30, 40, 50} {
		p := packs[i]
		require.Equal(t, (100-saving)*packs[0].Cents*p.Quantity, 100*p.Cents*packs[0].Quantity)
	}
}

func TestPriceRoundsUpOnceWithinEachTier(t *testing.T) {
	for _, q := range []uint32{0, 1, 5, 10, 14, 16, 3001, 3005, math.MaxUint32} {
		_, err := wallet.Price(q)
		require.ErrorIs(t, err, wallet.ErrInvalid)
	}
	for q, cents := range map[uint32]uint32{
		15: 60, 45: 180, 50: 200, 55: 214, 75: 267, 120: 387, 125: 400, 130: 413, 250: 723,
		345: 968, 350: 980, 355: 991, 995: 2390, 1000: 2400, 1005: 2409, 1875: 3975, 2995: 5991, 3000: 6000,
	} {
		price, err := wallet.Price(q)
		require.NoError(t, err)
		require.Equal(t, wallet.Quote{Quantity: q, Cents: cents}, price)
	}
}

func TestSplittingAnyShortfallCannotLowerItsPrice(t *testing.T) {
	var cents [3001]uint32
	for total := uint32(15); total <= 3000; total += 5 {
		price, err := wallet.Price(total)
		require.NoError(t, err)
		cents[total] = price.Cents
		require.Greater(t, cents[total], cents[total-5])
		for part := uint32(15); part <= total/2; part += 5 {
			if cents[part]+cents[total-part] < cents[total] {
				t.Fatalf("buying %d and %d separately costs less than %d", part, total-part, total)
			}
		}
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
	largest := wallet.Quote{Quantity: 3000}
	require.True(t, largest.Covers(3000, 0))
	require.True(t, largest.Covers(350, -2649))
	require.False(t, largest.Covers(3000, -1))
	require.False(t, (wallet.Quote{Quantity: 3005}).Covers(3000, -1))
}
