package postgres_played_store_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_balance_handler/balance_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played/postgres_played_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played/usecases/keep_days_played_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheLatestDaysToldAreKeptAndTheBalanceTellsThem(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)
	store := postgres_played_store.New(db)
	keep := keep_days_played_usecase.New(db, store)
	ada := wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	at := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

	none, err := store.DaysPlayed(t.Context(), ada)
	require.NoError(t, err)
	assert.Zero(t, none)

	require.NoError(t, keep.Execute(t.Context(), keep_days_played_usecase.In{Account: ada, Days: 8, DecidedAt: at}))
	require.NoError(t, keep.Execute(t.Context(), keep_days_played_usecase.In{Account: ada, Days: 7, DecidedAt: at.Add(-time.Hour)}))

	var days played.Days
	require.NoError(t, db.InTx(t.Context(), func(ctx context.Context) error {
		var err error
		days, err = store.Days(ctx, ada)
		return err //nolint:wrapcheck // the store names it.
	}))
	assert.Equal(t, played.Snapshot{Account: ada, Days: 8, DecidedAt: at}, days.TakeSnapshot())
	balance, err := balance_query.NewPostgresQuery(db).Balance(t.Context(), ada)
	require.NoError(t, err)
	assert.Equal(t, uint64(8), balance.GetDaysPlayed())

	require.NoError(t, store.Forget(t.Context(), ada))
	gone, err := store.DaysPlayed(t.Context(), ada)
	require.NoError(t, err)
	assert.Zero(t, gone)
}
