package postgres_key_store_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys/postgres_key_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

const (
	adas = keys.Key("0123456789abcdef0123456789abcdef")
	bobs = keys.Key("fedcba9876543210fedcba9876543210")
)

// The mails draw the keys: a test writes them as the mails will.
func keep(t *testing.T, db *cppg.Postgres, account keys.AccountID, key keys.Key) {
	t.Helper()
	_, err := db.On(t.Context()).ExecContext(t.Context(),
		`INSERT INTO keys (account_id, key, drawn_at) VALUES ($1, $2, $3)`, uuid.UUID(account), string(key), time.Now())
	require.NoError(t, err)
}

func TestAKeyNamesTheAccountThatHoldsItUntilTheAccountIsForgotten(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "promo", migrations.FS)
	store := postgres_key_store.New(db)
	ada, bob := keys.AccountID(uuid.New()), keys.AccountID(uuid.New())
	keep(t, db, ada, adas)
	keep(t, db, bob, bobs)

	held, err := store.AccountOf(t.Context(), adas)
	require.NoError(t, err)
	assert.Equal(t, ada, held)

	require.NoError(t, store.Forget(t.Context(), ada))
	require.NoError(t, store.Forget(t.Context(), ada), "forgotten twice")

	_, err = store.AccountOf(t.Context(), adas)
	require.ErrorIs(t, err, keys.ErrUnknownKey)
	held, err = store.AccountOf(t.Context(), bobs)
	require.NoError(t, err)
	assert.Equal(t, bob, held)
}

func TestAKeyNeverDrawnIsUnknown(t *testing.T) {
	store := postgres_key_store.New(cppgtest.StartServer(t).OpenSchema(t, "promo", migrations.FS))

	_, err := store.AccountOf(t.Context(), adas)

	assert.ErrorIs(t, err, keys.ErrUnknownKey)
}

func TestTheTableHoldsOneKeyPerAccountAndOneAccountPerKeyOfTheKeysShape(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "promo", migrations.FS)
	ada, bob := uuid.New(), uuid.New()
	insert := func(account uuid.UUID, key string) error {
		_, err := db.On(t.Context()).ExecContext(t.Context(),
			`INSERT INTO keys (account_id, key, drawn_at) VALUES ($1, $2, now())`, account, key)
		return err //nolint:wrapcheck // the test reads postgres' refusal.
	}

	require.NoError(t, insert(ada, string(adas)))
	require.Error(t, insert(ada, string(bobs)), "a second key for one account")
	require.Error(t, insert(bob, string(adas)), "one key for a second account")
	require.Error(t, insert(bob, "0123456789ABCDEF0123456789ABCDEF"), "not the key's shape")
}

// The first mail an account needs a key for draws it, and every mail after reads that one.
func TestAKeyIsDrawnOnceForAnAccount(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "promo", migrations.FS)
	store := postgres_key_store.New(db)
	ada := keys.AccountID(uuid.New())

	first, err := store.Drawn(t.Context(), ada, adas, time.Now())
	require.NoError(t, err)
	again, err := store.Drawn(t.Context(), ada, bobs, time.Now())
	require.NoError(t, err)

	assert.Equal(t, adas, first)
	assert.Equal(t, adas, again, "the key drawn later is not kept")
	held, err := store.AccountOf(t.Context(), adas)
	require.NoError(t, err)
	assert.Equal(t, ada, held)
	_, err = store.AccountOf(t.Context(), bobs)
	require.ErrorIs(t, err, keys.ErrUnknownKey)
}
