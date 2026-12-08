package postgres_offers_store_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers/postgres_offers_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates/postgres_rates_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheMigrationSeedsAnOfferOfEachKind(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)

	kept, err := postgres_offers_store.New(db).Offers(t.Context())
	require.NoError(t, err)

	want, err := offers.OffersOf(offers.Seeded())
	require.NoError(t, err)
	assert.Equal(t, want, kept)
}

func TestSavedOffersAreReadBackAndLeaveTheRatesAsTheyWere(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)
	store := postgres_offers_store.New(db)
	rates, err := postgres_rates_store.New(db).Rates(t.Context())
	require.NoError(t, err)
	want := offers.Offers{{Item: "bomb", Quantity: 2, Price: 90}, {Item: offers.StreakFreeze, Quantity: 1, Price: 80}}

	require.NoError(t, store.Save(t.Context(), want))
	kept, err := store.Offers(t.Context())
	require.NoError(t, err)
	assert.Equal(t, want, kept)
	require.NoError(t, store.Save(t.Context(), offers.Offers{}))
	none, err := store.Offers(t.Context())
	require.NoError(t, err)
	assert.Empty(t, none)

	after, err := postgres_rates_store.New(db).Rates(t.Context())
	require.NoError(t, err)
	assert.Equal(t, rates, after)
}
