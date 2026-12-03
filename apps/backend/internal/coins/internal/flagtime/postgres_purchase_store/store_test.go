package postgres_purchase_store_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/postgres_purchase_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/postgres_sale_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestAPurchaseIsKeptThenDeliveredAndForgotten(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)
	store := postgres_purchase_store.New(db)
	ada := wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	at := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	id := flagtime.ID{15: 7}
	bought, _, _, err := flagtime.Bought(id, flagtime.Offer{Period: flagtime.Year, Price: 5760},
		wallets.Snapshot{Account: ada, Balance: 6000}.Restore(), at)
	require.NoError(t, err)

	_, err = store.Purchase(t.Context(), id)
	require.ErrorIs(t, err, flagtime.ErrNoPurchase)
	require.NoError(t, store.Save(t.Context(), bought))
	kept, err := store.Purchase(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, bought.TakeSnapshot(), kept.TakeSnapshot())

	held, err := kept.Held()
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), held))
	kept, err = store.Purchase(t.Context(), id)
	require.NoError(t, err)
	assert.True(t, kept.TakeSnapshot().Delivered)

	require.NoError(t, store.Forget(t.Context(), ada))
	_, err = store.Purchase(t.Context(), id)
	require.ErrorIs(t, err, flagtime.ErrNoPurchase)
}

func TestTheSaleIsTheSeededOneThenTheOneSaved(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)
	store := postgres_sale_store.New(db)

	seeded, err := flagtime.SaleOf(flagtime.Seeded())
	require.NoError(t, err)
	kept, err := store.Sale(t.Context())
	require.NoError(t, err)
	assert.Equal(t, seeded, kept)

	changed := flagtime.Sale{DaysPlayed: 14, Offers: []flagtime.Offer{{Period: flagtime.Month, Price: 1200}}}
	require.NoError(t, store.Save(t.Context(), changed))
	kept, err = store.Sale(t.Context())
	require.NoError(t, err)
	assert.Equal(t, changed, kept)
}
