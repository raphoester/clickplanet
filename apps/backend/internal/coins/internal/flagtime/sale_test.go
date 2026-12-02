package flagtime_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
)

func TestTheSeededSaleReadsAndWritesBack(t *testing.T) {
	sale, err := flagtime.SaleOf(flagtime.Seeded())
	require.NoError(t, err)
	assert.Equal(t, flagtime.Sale{DaysPlayed: 7, Offers: []flagtime.Offer{
		{Period: flagtime.Week, Price: 19200}, {Period: flagtime.Month, Price: 48000}, {Period: flagtime.Year, Price: 288000},
	}}, sale)
	assert.Equal(t, flagtime.Seeded().String(), sale.Snapshot().String())
}

func TestASaleThatCannotBeSoldNamesEachProblem(t *testing.T) {
	_, err := flagtime.SaleOf(&coinsv1.FlagTimeSale{Offers: []*coinsv1.FlagTimeOffer{
		{Price: 10},
		{Period: flagsv1.TimePeriod_TIME_PERIOD_WEEK},
		{Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, Price: 1},
		{Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, Price: 2},
	}})
	require.ErrorIs(t, err, flagtime.ErrInvalidSale)
	assert.Contains(t, err.Error(), "flag_time.offers[0] has no period")
	assert.Contains(t, err.Error(), "flag_time.offers[1] costs 0")
	assert.Contains(t, err.Error(), "flag_time.offers[3] sells a month again")
}

func TestAnOfferIsSoldAtItsPriceFromTheDaysPlayed(t *testing.T) {
	sale, err := flagtime.SaleOf(flagtime.Seeded())
	require.NoError(t, err)
	month := flagtime.Offer{Period: flagtime.Month, Price: 48000}

	sold, err := sale.Sold(month, 7)
	require.NoError(t, err)
	assert.Equal(t, month, sold)

	_, err = sale.Sold(month, 6)
	require.ErrorIs(t, err, flagtime.ErrTooNew)
	_, err = sale.Sold(flagtime.Offer{Period: flagtime.Month, Price: 45000}, 30)
	require.ErrorIs(t, err, flagtime.ErrNotOnSale, "a price the page showed before a change")

	none, err := flagtime.SaleOf(&coinsv1.FlagTimeSale{})
	require.NoError(t, err)
	_, err = none.Sold(month, 30)
	require.ErrorIs(t, err, flagtime.ErrNotOnSale, "an empty sale sells nothing")
}
