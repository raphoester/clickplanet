package postgres_optout_store_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/postgres_optout_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var noon = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func outAt(t *testing.T, db *cppg.Postgres, account optouts.AccountID) (time.Time, bool) {
	t.Helper()
	var at []time.Time
	rows, err := db.On(t.Context()).QueryContext(t.Context(),
		`SELECT opted_out_at FROM optouts WHERE account_id = $1`, uuid.UUID(account))
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var one time.Time
		require.NoError(t, rows.Scan(&one))
		at = append(at, one.UTC())
	}
	require.NoError(t, rows.Err())
	if len(at) == 0 {
		return time.Time{}, false
	}
	return at[0], true
}

func TestANoIsKeptOnceWithItsFirstTimeUntilForgotten(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "promo", migrations.FS)
	store := postgres_optout_store.New(db)
	ada, bob := optouts.AccountID(uuid.New()), optouts.AccountID(uuid.New())

	require.NoError(t, store.Keep(t.Context(), ada, noon))
	require.NoError(t, store.Keep(t.Context(), ada, noon.Add(time.Hour)), "said again")

	at, out := outAt(t, db, ada)
	assert.True(t, out)
	assert.Equal(t, noon, at)
	_, out = outAt(t, db, bob)
	assert.False(t, out, "no row means in")

	require.NoError(t, store.Forget(t.Context(), ada))
	require.NoError(t, store.Forget(t.Context(), ada), "forgotten twice")
	_, out = outAt(t, db, ada)
	assert.False(t, out)
}

// The round reads every no once.
func TestEveryNoIsReadAtOnce(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "promo", migrations.FS)
	store := postgres_optout_store.New(db)
	ada, bob := optouts.AccountID(uuid.New()), optouts.AccountID(uuid.New())
	require.NoError(t, store.Keep(t.Context(), ada, noon))
	require.NoError(t, store.Keep(t.Context(), bob, noon))
	require.NoError(t, store.Forget(t.Context(), bob))

	all, err := store.All(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []optouts.AccountID{ada}, all)
}
