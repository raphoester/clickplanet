package postgres_rates_store_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates/postgres_rates_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheMigrationSeedsTheDefaultRates(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)

	kept, err := postgres_rates_store.New(db).Rates(t.Context())
	require.NoError(t, err)

	assert.True(t, proto.Equal(rates.Seeded(), kept.Snapshot()), "%v", kept.Snapshot())
}

func TestSavedRatesAreReadBack(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)
	store := postgres_rates_store.New(db)
	doubled := rates.Seeded()
	doubled.Missions.CatchBoxes.Coins = proto.Uint32(20)
	want, err := rates.RatesOf(doubled)
	require.NoError(t, err)

	require.NoError(t, store.Save(t.Context(), want))

	kept, err := store.Rates(t.Context())
	require.NoError(t, err)
	assert.Equal(t, want, kept)
}
