package rules_query_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_rules_handler/rules_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/rules/postgres_rules_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheRulesAreReadAsTheStoreKeptThem(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "clashes", migrations.FS)
	message := &clashesv1.Rules{
		OrganiserLevel: 10, RegionSharePercent: 60, LeastRegionTiles: 150, MostBet: 500, MostTeamSize: 3,
		MostCountries: 2, FreeOrganised: 2, FreeJoined: 8, StartDelayMs: 3000,
		Games: []minigamesv1.Game{minigamesv1.Game_GAME_PLANE, minigamesv1.Game_GAME_LOOP},
	}
	saved, err := rules.RulesOf(message)
	require.NoError(t, err)
	require.NoError(t, postgres_rules_store.New(db).Save(t.Context(), saved))

	answer, err := rules_query.NewPostgresQuery(db).Rules(t.Context())

	require.NoError(t, err)
	assert.True(t, proto.Equal(&clashesv1.GetRulesResponse{Rules: message}, answer), "%v", answer)
}

func TestTheRulesShippedLetALevel12PlayerOrganise(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "clashes", migrations.FS)

	answer, err := rules_query.NewPostgresQuery(db).Rules(t.Context())

	require.NoError(t, err)
	assert.Equal(t, uint32(12), answer.GetRules().GetOrganiserLevel(), "the migration seeds the rules GetClashRules answers")
	assert.Equal(t, uint32(4), answer.GetRules().GetMostCountries())
}

func TestTheRulesShippedOfferAllThreeGames(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "clashes", migrations.FS)

	answer, err := rules_query.NewPostgresQuery(db).Rules(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []minigamesv1.Game{
		minigamesv1.Game_GAME_PLANE, minigamesv1.Game_GAME_LOOP, minigamesv1.Game_GAME_FLAG,
	}, answer.GetRules().GetGames())
}
