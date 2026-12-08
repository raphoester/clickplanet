package scenarios_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_scenarios_handler/scenarios_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/postgres_scenario_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/scenariomessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheOperatorReadsEveryScenarioAsSavedByName(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "promo", migrations.FS)
	other := scenarios.TestFlagWaiting()
	other.Name, other.On = "a-flag-waiting", false
	require.NoError(t, postgres_scenario_store.New(db).Save(t.Context(), scenarios.Restored(other), time.Now()))

	read, err := scenarios_query.NewPostgresQuery(db, []string{"flag-waiting"}).Scenarios(t.Context())
	require.NoError(t, err)

	require.Len(t, read.GetScenarios(), 2, "the seeded one and the one saved")
	assert.True(t, proto.Equal(scenariomessage.Encode(other), read.GetScenarios()[0]), "got %v", read.GetScenarios()[0])
	assert.True(t, proto.Equal(scenariomessage.Encode(scenarios.TestFlagWaiting()), read.GetScenarios()[1]))
	assert.Equal(t, []string{"flag-waiting"}, read.GetAudiences())
}
