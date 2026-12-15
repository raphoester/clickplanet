package postgres_rules_store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/rules/postgres_rules_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheSeededRulesAreTheOwners(t *testing.T) {
	store := postgres_rules_store.New(cppgtest.StartServer(t).OpenNewSchema(t, "clashes", migrations.FS))

	kept, err := store.Rules(t.Context())

	require.NoError(t, err)
	assert.Equal(t, clash.RulesSnapshot{
		OrganiserLevel: 12, RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 5,
		MostCountries: 4, FreeOrganised: 3, FreeJoined: 10, StartDelay: 5 * time.Second,
		Games: []clash.Game{clash.GamePlane, clash.GameLoop},
	}, kept.Snapshot())
}

func TestSavedRulesReadBack(t *testing.T) {
	store := postgres_rules_store.New(cppgtest.StartServer(t).OpenNewSchema(t, "clashes", migrations.FS))
	saved, err := clash.RulesOf(clash.RulesSnapshot{
		OrganiserLevel: 3, RegionSharePercent: 30, LeastRegionTiles: 20, MostBet: 50, MostTeamSize: 2,
		MostCountries: 2, FreeOrganised: 1, FreeJoined: 2, StartDelay: 2 * time.Second,
		Games: []clash.Game{clash.GamePlane, clash.GameLoop},
	})
	require.NoError(t, err)

	require.NoError(t, store.Save(t.Context(), saved))

	kept, err := store.Rules(t.Context())
	require.NoError(t, err)
	assert.Equal(t, saved, kept)
}
