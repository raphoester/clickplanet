package forget_departure_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/inmemory_departure_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/usecases/forget_departure_usecase"
)

func TestAForgottenAccountLeavesNoDepartureBehindTwiceOrNot(t *testing.T) {
	store := inmemory_departure_store.New()
	account := departures.AccountID{15: 1}
	require.NoError(t, store.Change(t.Context(), account, func(d departures.Departure) departures.Departure {
		return d.Decided(departures.Leaves(time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)))
	}))
	forget := forget_departure_usecase.New(store)

	require.NoError(t, forget.Execute(t.Context(), account))
	require.NoError(t, forget.Execute(t.Context(), account), "told again")

	departure, err := store.Departure(t.Context(), account)
	require.NoError(t, err)
	assert.Equal(t, departures.Departure{}, departure)
}
