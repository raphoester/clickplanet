package decide_departure_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/inmemory_departure_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/usecases/decide_departure_usecase"
)

var (
	start   = time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)
	account = departures.AccountID{15: 1}
)

func kept(t *testing.T, store *inmemory_departure_store.Store) departures.Snapshot {
	t.Helper()
	departure, err := store.Departure(t.Context(), account)
	require.NoError(t, err)
	return departure.TakeSnapshot()
}

func TestALeavingAccountIsKeptLeavingUntilALaterReturn(t *testing.T) {
	store := inmemory_departure_store.New()
	useCase := decide_departure_usecase.New(store)

	require.NoError(t, useCase.Execute(t.Context(), account, departures.Leaves(start)))
	assert.Equal(t, departures.Snapshot{Leaving: true, DecidedAt: start}, kept(t, store))

	require.NoError(t, useCase.Execute(t.Context(), account, departures.Returns(start.Add(time.Hour))))
	assert.Equal(t, departures.Snapshot{DecidedAt: start.Add(time.Hour)}, kept(t, store))
}

func TestEachDecisionToldTwiceIsKeptOnce(t *testing.T) {
	store := inmemory_departure_store.New()
	useCase := decide_departure_usecase.New(store)

	require.NoError(t, useCase.Execute(t.Context(), account, departures.Leaves(start)))
	require.NoError(t, useCase.Execute(t.Context(), account, departures.Returns(start.Add(time.Hour))))
	require.NoError(t, useCase.Execute(t.Context(), account, departures.Leaves(start)))
	require.NoError(t, useCase.Execute(t.Context(), account, departures.Returns(start.Add(time.Hour))))

	assert.Equal(t, departures.Snapshot{DecidedAt: start.Add(time.Hour)}, kept(t, store))
}

func TestALeavingHeardAfterALaterReturnLeavesTheAccountIn(t *testing.T) {
	store := inmemory_departure_store.New()
	useCase := decide_departure_usecase.New(store)

	require.NoError(t, useCase.Execute(t.Context(), account, departures.Returns(start.Add(time.Hour))))
	require.NoError(t, useCase.Execute(t.Context(), account, departures.Leaves(start)))

	assert.Equal(t, departures.Snapshot{DecidedAt: start.Add(time.Hour)}, kept(t, store))
}

func TestAReturnHeardAfterALaterLeavingLeavesTheAccountLeaving(t *testing.T) {
	store := inmemory_departure_store.New()
	useCase := decide_departure_usecase.New(store)

	require.NoError(t, useCase.Execute(t.Context(), account, departures.Leaves(start.Add(2*time.Hour))))
	require.NoError(t, useCase.Execute(t.Context(), account, departures.Returns(start.Add(time.Hour))))

	assert.Equal(t, departures.Snapshot{Leaving: true, DecidedAt: start.Add(2 * time.Hour)}, kept(t, store))
}

func TestADecisionWithNoTimeIsRefused(t *testing.T) {
	store := inmemory_departure_store.New()

	err := decide_departure_usecase.New(store).Execute(t.Context(), account, departures.Leaves(time.Time{}))

	require.ErrorIs(t, err, departures.ErrNoTime)
	assert.Equal(t, departures.Snapshot{}, kept(t, store))
}
