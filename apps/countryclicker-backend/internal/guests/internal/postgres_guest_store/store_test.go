package postgres_guest_store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/guests/internal/guest"
	"github.com/raphoester/countryclicker-backend/internal/guests/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/guests/internal/postgres_guest_store"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg/cppgtest"
)

var server = &cppgtest.Server{}

func TestMain(m *testing.M) {
	server.Run(m)
}

func TestAGuestSavedIsReadBackByItsToken(t *testing.T) {
	store := postgres_guest_store.New(server.CreateDatabase(t).OpenSchema(t, "guests", migrations.FS))
	arrival, err := guest.NewArrival(time.Now().UTC().Truncate(time.Microsecond))
	require.NoError(t, err)

	require.NoError(t, store.Save(t.Context(), arrival.Guest, arrival.Token))

	read, err := store.ByToken(t.Context(), arrival.Token)
	require.NoError(t, err)
	assert.Equal(t, arrival.Guest.ID, read.ID)
	assert.Equal(t, arrival.Guest.Name, read.Name)
	assert.True(t, arrival.Guest.CreatedAt.Equal(read.CreatedAt))
}

func TestATokenNoGuestHasIsUnknown(t *testing.T) {
	store := postgres_guest_store.New(server.CreateDatabase(t).OpenSchema(t, "guests", migrations.FS))

	_, err := store.ByToken(t.Context(), guest.Token("nobody"))

	require.ErrorIs(t, err, guest.ErrUnknown)
}

func TestARenamedGuestIsReadBackUnderItsNewName(t *testing.T) {
	store := postgres_guest_store.New(server.CreateDatabase(t).OpenSchema(t, "guests", migrations.FS))
	arrival, err := guest.NewArrival(time.Now())
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), arrival.Guest, arrival.Token))

	require.NoError(t, store.Rename(t.Context(), arrival.Guest.ID, "Ada Lovelace"))

	read, err := store.ByToken(t.Context(), arrival.Token)
	require.NoError(t, err)
	assert.Equal(t, guest.Name("Ada Lovelace"), read.Name)
}

func TestRenamingAGuestNobodyIsIsUnknown(t *testing.T) {
	store := postgres_guest_store.New(server.CreateDatabase(t).OpenSchema(t, "guests", migrations.FS))
	arrival, err := guest.NewArrival(time.Now())
	require.NoError(t, err)

	require.ErrorIs(t, store.Rename(t.Context(), arrival.Guest.ID, "Ada"), guest.ErrUnknown)
}
