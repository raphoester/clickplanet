package rule_sets_query_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_rules_handler/rule_sets_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

func TestTheSetsComeDefaultFirstAsTheMigrationSeedsItThenByName(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "progression", migrations.FS)
	parts := cprules.Parts[*progressionv1.Rules]{stats.Part}
	set, err := stats.RulesNamed("generous", 5).Restore(parts, stats.SeededRules())
	require.NoError(t, err)
	require.NoError(t, cprules.NewPostgresStore(db, parts).Save(t.Context(), set))
	_, err = db.On(t.Context()).ExecContext(t.Context(), `
		INSERT INTO rule_sets (name, rules) VALUES ('broken', '{"streak": {"freezesHeld": 99}}')`)
	require.NoError(t, err)

	sets, err := rule_sets_query.NewPostgresQuery(db).Sets(t.Context())
	require.NoError(t, err)

	require.Len(t, sets, 3)
	assert.True(t, proto.Equal(&progressionv1.RuleSet{Name: "default", Rules: stats.SeededRules().Rules}, sets[0]), "%v", sets[0])
	assert.Equal(t, uint32(99), sets[1].GetRules().GetStreak().GetFreezesHeld(), "a set that cannot play is listed, so it can be mended")
	assert.True(t, proto.Equal(&progressionv1.RuleSet{Name: "generous", Rules: stats.RulesNamed("generous", 5).Rules}, sets[2]), "%v", sets[2])
}
