package player_returned_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/inmemory_departure_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/usecases/decide_departure_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/subscribers/player_leaving_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/subscribers/player_returned_subscriber"
)

var (
	ada  = departures.AccountID{15: 1}
	noon = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
)

func returned(at time.Time) *playerv1.PlayerReturned {
	return &playerv1.PlayerReturned{AccountId: ada.String(), DecidedAt: timestamppb.New(at)}
}

func kept(t *testing.T, store *inmemory_departure_store.Store) departures.Snapshot {
	t.Helper()
	departure, err := store.Departure(t.Context(), ada)
	require.NoError(t, err)
	return departure.TakeSnapshot()
}

func TestAReturnLaterThanTheLeavingBringsTheAccountBackTwiceOrNot(t *testing.T) {
	store := inmemory_departure_store.New()
	require.NoError(t, player_leaving_subscriber.New(decide_departure_usecase.New(store)).Handle(t.Context(),
		&playerv1.PlayerLeaving{AccountId: ada.String(), DecidedAt: timestamppb.New(noon.Add(-time.Hour))}))
	subscriber := player_returned_subscriber.New(decide_departure_usecase.New(store))

	require.NoError(t, subscriber.Handle(t.Context(), returned(noon)))
	require.NoError(t, subscriber.Handle(t.Context(), returned(noon)), "told again")

	assert.Equal(t, departures.Snapshot{DecidedAt: noon}, kept(t, store))
}

func TestAReturnHeardAfterALaterLeavingChangesNothing(t *testing.T) {
	store := inmemory_departure_store.New()
	require.NoError(t, player_leaving_subscriber.New(decide_departure_usecase.New(store)).Handle(t.Context(),
		&playerv1.PlayerLeaving{AccountId: ada.String(), DecidedAt: timestamppb.New(noon.Add(time.Hour))}))

	require.NoError(t, player_returned_subscriber.New(decide_departure_usecase.New(store)).Handle(t.Context(), returned(noon)))

	assert.Equal(t, departures.Snapshot{Leaving: true, DecidedAt: noon.Add(time.Hour)}, kept(t, store))
}

func TestAReturnHeardBeforeItsLeavingIsKeptAndTheLeavingFindsIt(t *testing.T) {
	store := inmemory_departure_store.New()

	require.NoError(t, player_returned_subscriber.New(decide_departure_usecase.New(store)).Handle(t.Context(), returned(noon)))
	require.NoError(t, player_leaving_subscriber.New(decide_departure_usecase.New(store)).Handle(t.Context(),
		&playerv1.PlayerLeaving{AccountId: ada.String(), DecidedAt: timestamppb.New(noon.Add(-time.Hour))}))

	assert.Equal(t, departures.Snapshot{DecidedAt: noon}, kept(t, store), "the leaving was decided first")
}

func TestADecisionWithNoTimeIsRefused(t *testing.T) {
	err := player_returned_subscriber.New(decide_departure_usecase.New(inmemory_departure_store.New())).Handle(t.Context(),
		&playerv1.PlayerReturned{AccountId: ada.String()})

	assert.ErrorIs(t, err, departures.ErrNoTime)
}

func TestAnEventWithNoAccountIsRefused(t *testing.T) {
	err := player_returned_subscriber.New(decide_departure_usecase.New(inmemory_departure_store.New())).Handle(t.Context(),
		&playerv1.PlayerReturned{AccountId: "not-a-uuid", DecidedAt: timestamppb.New(noon)})

	assert.ErrorIs(t, err, accounts.ErrInvalidAccount)
}
