package wallet_test

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/margins"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/packsale"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func TestVoidSetIncludesAllThreePiecesFor125Shekels(t *testing.T) {
	items := []cosmetics.Item{
		{ItemID: "frame.void", Slot: cosmetics.Frame},
		{ItemID: "emotes.void", Slot: cosmetics.EmotePack},
		{ItemID: "effect.void", Slot: cosmetics.Effect},
	}
	catalog, err := cosmetics.NewCatalog([]cosmetics.Offer{{
		ProductID: "pack.void", WalletOnly: true, Amount: 500, Currency: "eur", Items: items,
	}})
	require.NoError(t, err)
	catalog.WalletEnabled = true
	service := wallet.New(cptime.SystemClock{}, catalog, nil, nil, nil)
	require.Contains(t, service.Offers(), wallet.Offer{SKU: "pack.void", Cost: 125, Items: items})
}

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
	list := wallet.Tariff{}
	q := wallet.Quote{Quantity: 15, Cents: 60}
	require.True(t, list.Covers(q, 5, 0))
	require.True(t, list.Covers(q, 75, 61))
	require.False(t, list.Covers(q, 75, 59))
	require.False(t, list.Covers(q, 75, 75))
	require.False(t, list.Covers(q, 75, math.MinInt64))
	require.True(t, list.Covers(wallet.Quote{Quantity: 80}, 75, -1))
	largest := wallet.Quote{Quantity: 3000}
	require.True(t, list.Covers(largest, 3000, 0))
	require.True(t, list.Covers(largest, 350, -2649))
	require.False(t, list.Covers(largest, 3000, -1))
	require.False(t, list.Covers(wallet.Quote{Quantity: 3005}, 3000, -1))
}

var (
	saleStarts = time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	saleEnds   = time.Date(2026, 12, 27, 23, 0, 0, 0, time.UTC)
)

func worstCase(t *testing.T) margins.Rule {
	t.Helper()
	rule, err := margins.Snapshot{FixedCents: 26, PercentBasisPoints: 565, VATPercent: 27, MinimumCents: 50}.Restore()
	require.NoError(t, err)
	return rule
}

func pricing(t *testing.T, percentOff uint32) wallet.Pricing {
	t.Helper()
	sale, err := packsale.Snapshot{Name: packsale.Christmas, PercentOff: percentOff, From: saleStarts, Until: saleEnds}.Restore()
	require.NoError(t, err)
	p, err := wallet.NewPricing(sale, worstCase(t))
	require.NoError(t, err)
	return p
}

func TestASaleCutsEveryPackAndKeepsItsListPrice(t *testing.T) {
	tariff := pricing(t, 30).At(saleStarts)
	require.Equal(t, []wallet.Pack{
		{Quote: wallet.Quote{Quantity: 50, Cents: 140}, ListCents: 200},
		{Quote: wallet.Quote{Quantity: 125, Cents: 280}, ListCents: 400},
		{Quote: wallet.Quote{Quantity: 350, Cents: 686}, ListCents: 980},
		{Quote: wallet.Quote{Quantity: 1000, Cents: 1680}, ListCents: 2400},
		{Quote: wallet.Quote{Quantity: 3000, Cents: 4200}, ListCents: 6000},
	}, tariff.Packs())
	assert.Equal(t, uint32(30), tariff.Sale().PercentOff())
}

func TestOutsideItsTimeTheSaleIsTheList(t *testing.T) {
	p := pricing(t, 30)
	for _, at := range []time.Time{saleStarts.Add(-time.Second), saleEnds} {
		tariff := p.At(at)
		assert.False(t, tariff.Sale().On())
		assert.Equal(t, wallet.Pack{Quote: wallet.Quote{Quantity: 50, Cents: 200}}, tariff.Packs()[0])
		assert.Equal(t, uint32(15), tariff.Smallest())
	}
}

func TestASaleShortfallFollowsTheSalesPackPoints(t *testing.T) {
	tariff := pricing(t, 30).At(saleStarts)
	for q, cents := range map[uint32]uint32{50: 140, 75: 187, 125: 280, 350: 686, 3000: 4200} {
		price, err := tariff.Price(q)
		require.NoError(t, err)
		assert.Equal(t, cents, price.Cents, "%d Shekels", q)
	}
}

func TestAShortfallUnderTheFloorBuysMoreShekelsNotADearerPrice(t *testing.T) {
	half := pricing(t, 50).At(saleStarts)
	assert.Equal(t, uint32(25), half.Smallest(), "15 cost 30 cents and 20 cost 40: under Stripe's 50")
	smallest, err := half.Price(25)
	require.NoError(t, err)
	assert.Equal(t, wallet.Quote{Quantity: 25, Cents: 50}, smallest)
	assert.True(t, half.Covers(smallest, 5, 0))
	assert.False(t, half.Covers(wallet.Quote{Quantity: 15, Cents: 30}, 5, 0))
	assert.True(t, half.Covers(wallet.Quote{Quantity: 30, Cents: 60}, 30, 0))
	assert.Equal(t, uint32(20), pricing(t, 30).At(saleStarts).Smallest(), "15 cost 42 cents, 20 cost 56")
}

func TestSplittingASaleShortfallCannotLowerItsPrice(t *testing.T) {
	tariff := pricing(t, 33).At(saleStarts)
	var cents [3001]uint32
	for total := uint32(15); total <= 3000; total += 5 {
		price, err := tariff.Price(total)
		require.NoError(t, err)
		cents[total] = price.Cents
		require.GreaterOrEqual(t, cents[total], cents[total-5])
		for part := uint32(15); part <= total/2; part += 5 {
			if cents[part]+cents[total-part] < cents[total] {
				t.Fatalf("buying %d and %d separately costs less than %d", part, total-part, total)
			}
		}
	}
}

func TestASaleThatWouldSellAPackAtALossIsRefused(t *testing.T) {
	sale, err := packsale.Snapshot{Name: packsale.Plain, PercentOff: 80, From: saleStarts, Until: saleEnds}.Restore()
	require.NoError(t, err)
	_, err = wallet.NewPricing(sale, worstCase(t))
	require.ErrorIs(t, err, wallet.ErrInvalid, "the 50 pack would cost 40 cents")
	_, err = wallet.NewPricing(packsale.Sale{}, worstCase(t))
	require.NoError(t, err)
	dear, err := margins.Snapshot{FixedCents: 60, PercentBasisPoints: 565, VATPercent: 27, MinimumCents: 50}.Restore()
	require.NoError(t, err)
	list, err := wallet.NewPricing(packsale.Sale{}, dear)
	require.NoError(t, err)
	assert.Equal(t, uint32(25), list.At(saleStarts).Smallest(), "a dearer fee makes the smallest shortfall bigger")
	strict, err := margins.Snapshot{FixedCents: 160, PercentBasisPoints: 565, VATPercent: 27, MinimumCents: 50}.Restore()
	require.NoError(t, err)
	_, err = wallet.NewPricing(packsale.Sale{}, strict)
	require.ErrorIs(t, err, wallet.ErrInvalid, "the 50 pack's €2 would leave nothing")
}

func TestAnUnpricedFlagDurationRequiresReview(t *testing.T) {
	value, err := wallet.FlagValue(plans.Plan("unpriced"))
	require.ErrorIs(t, err, wallet.ErrUnknown)
	require.Zero(t, value)
}
