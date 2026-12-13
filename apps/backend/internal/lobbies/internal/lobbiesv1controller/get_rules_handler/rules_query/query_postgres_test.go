package rules_query_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/get_rules_handler/rules_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/rules/postgres_rules_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheRulesAreReadAsTheStoreKeptThem(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "lobbies", migrations.FS)
	message := &lobbiesv1.Rules{
		OrganiserLevel: 10, RegionSharePercent: 60, LeastRegionTiles: 150, MostBet: 500, MostTeamSize: 3,
		MostCountries: 2, FreeOrganised: 2, FreeJoined: 8, StartDelayMs: 3000,
	}
	saved, err := rules.RulesOf(message)
	require.NoError(t, err)
	require.NoError(t, postgres_rules_store.New(db).Save(t.Context(), saved))

	answer, err := rules_query.NewPostgresQuery(db).Rules(t.Context())

	require.NoError(t, err)
	assert.True(t, proto.Equal(&lobbiesv1.GetRulesResponse{Rules: message}, answer), "%v", answer)
}
