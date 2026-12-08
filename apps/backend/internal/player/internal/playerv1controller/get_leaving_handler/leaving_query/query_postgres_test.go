package leaving_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/departures"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/departures/postgres_departure_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/playerv1controller/get_leaving_handler/leaving_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var (
	ada    = players.AccountID{15: 1}
	bob    = players.AccountID{15: 2}
	cyd    = players.AccountID{15: 3}
	monday = time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC)
)

// Promo asks it before each mail: an account leaving gets none, the ones player told before promo listened too.
func TestTheAccountsLeavingAreThoseWhoseLatestDecisionIsALeaving(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "player", migrations.FS)
	store := postgres_departure_store.New(db)
	decide := func(account players.AccountID, decisions ...departures.Decision) {
		t.Helper()
		for _, decision := range decisions {
			require.NoError(t, store.Change(t.Context(), account, func(d departures.Departure) departures.Departure {
				return d.Decided(decision)
			}))
		}
	}
	decide(ada, departures.Leaves(monday))
	decide(bob, departures.Leaves(monday), departures.Returns(monday.Add(time.Hour)))
	decide(cyd, departures.Returns(monday.Add(time.Hour)), departures.Leaves(monday))

	leaving, err := leaving_query.NewPostgresQuery(db).Leaving(t.Context(),
		[]players.AccountID{ada, bob, cyd, {15: 4}, ada})
	require.NoError(t, err)
	assert.Equal(t, []string{ada.String()}, leaving.GetAccountIds(),
		"once each; a return after its leaving, or heard before it, brings it back; an account never decided is not")
}
