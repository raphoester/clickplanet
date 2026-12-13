package postgres_rules_store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/rules/postgres_rules_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheSeededRulesAreTheOwners(t *testing.T) {
	store := postgres_rules_store.New(cppgtest.StartServer(t).OpenNewSchema(t, "lobbies", migrations.FS))

	kept, err := store.Rules(t.Context())

	require.NoError(t, err)
	assert.Equal(t, lobby.RulesSnapshot{
		OrganiserLevel: 12, RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 5,
		MostCountries: 4, FreeOrganised: 3, FreeJoined: 10, StartDelay: 5 * time.Second,
	}, kept.Snapshot())
}

func TestSavedRulesReadBack(t *testing.T) {
	store := postgres_rules_store.New(cppgtest.StartServer(t).OpenNewSchema(t, "lobbies", migrations.FS))
	saved, err := lobby.RulesOf(lobby.RulesSnapshot{
		OrganiserLevel: 3, RegionSharePercent: 30, LeastRegionTiles: 20, MostBet: 50, MostTeamSize: 2,
		MostCountries: 2, FreeOrganised: 1, FreeJoined: 2, StartDelay: 2 * time.Second,
	})
	require.NoError(t, err)

	require.NoError(t, store.Save(t.Context(), saved))

	kept, err := store.Rules(t.Context())
	require.NoError(t, err)
	assert.Equal(t, saved, kept)
}
