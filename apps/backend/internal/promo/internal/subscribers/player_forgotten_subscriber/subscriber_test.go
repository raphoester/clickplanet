package player_forgotten_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/inmemory_departure_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/usecases/forget_departure_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys/usecases/forget_key_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/usecases/forget_optout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/subscribers/player_forgotten_subscriber"
)

var (
	ada  = accounts.AccountID{15: 1}
	bob  = accounts.AccountID{15: 2}
	noon = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
)

func forgotten(account accounts.AccountID) *playerv1.PlayerForgotten {
	return &playerv1.PlayerForgotten{AccountId: account.String()}
}

func TestAForgottenAccountsNoGoesTwiceOrNot(t *testing.T) {
	store := optouts.NewMemoryStore()
	require.NoError(t, store.Keep(t.Context(), ada, noon))
	require.NoError(t, store.Keep(t.Context(), bob, noon))
	subscriber := player_forgotten_subscriber.New(forget_optout_usecase.New(store))

	require.NoError(t, subscriber.Handle(t.Context(), forgotten(ada)))
	require.NoError(t, subscriber.Handle(t.Context(), forgotten(ada)), "told again")

	_, out := store.Out(ada)
	assert.False(t, out)
	_, out = store.Out(bob)
	assert.True(t, out)
}

func TestAForgottenAccountsKeyGoesTwiceOrNot(t *testing.T) {
	store := keys.NewMemoryStore()
	store.Keep(ada, "0123456789abcdef0123456789abcdef")
	subscriber := player_forgotten_subscriber.New(forget_key_usecase.New(store))

	require.NoError(t, subscriber.Handle(t.Context(), forgotten(ada)))
	require.NoError(t, subscriber.Handle(t.Context(), forgotten(ada)), "told again")

	_, held := store.KeyOf(ada)
	assert.False(t, held)
}

func TestAForgottenAccountsDepartureGoesTwiceOrNot(t *testing.T) {
	store := inmemory_departure_store.New()
	require.NoError(t, store.Change(t.Context(), ada, func(d departures.Departure) departures.Departure {
		return d.Decided(departures.Leaves(noon))
	}))
	subscriber := player_forgotten_subscriber.New(forget_departure_usecase.New(store))

	require.NoError(t, subscriber.Handle(t.Context(), forgotten(ada)))
	require.NoError(t, subscriber.Handle(t.Context(), forgotten(ada)), "told again")

	departure, err := store.Departure(t.Context(), ada)
	require.NoError(t, err)
	assert.Equal(t, departures.Departure{}, departure)
}

func TestAForgetHeardOfAnAccountPromoKeepsNothingOfIsDone(t *testing.T) {
	store := optouts.NewMemoryStore()

	require.NoError(t, player_forgotten_subscriber.New(forget_optout_usecase.New(store)).Handle(t.Context(), forgotten(ada)))

	_, out := store.Out(ada)
	assert.False(t, out)
}

func TestAnEventWithNoAccountIsRefused(t *testing.T) {
	err := player_forgotten_subscriber.New(forget_optout_usecase.New(optouts.NewMemoryStore())).
		Handle(t.Context(), &playerv1.PlayerForgotten{})

	assert.ErrorIs(t, err, accounts.ErrInvalidAccount)
}
