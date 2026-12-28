package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"

	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonuses"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/rules/parts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := server.OpenNewSchema(t, "bonuses", migrations.FS)

	suite.Run(t, &cprules.StoreContractSuite[*bonusesv1.Rules]{
		NewStore: func() cprules.Store[*bonusesv1.Rules] {
			require.NoError(t, db.Purge(t.Context()))
			return cprules.NewPostgresStore(db, parts.All())
		},
		Parts:   parts.All(),
		Default: rules.Seeded(),
		Rush: func() *bonusesv1.Rules {
			return &bonusesv1.Rules{Spread: &bonusesv1.SpreadRules{MaxPerBox: proto.Uint32(6)}}
		},
		Other: func() *bonusesv1.Rules {
			return &bonusesv1.Rules{Enclose: &bonusesv1.EncloseRules{MaxPerBox: proto.Uint32(5)}}
		},
	})
}

func TestSpreadMigrationDoublesCustomRewardsAndPreservesInheritance(t *testing.T) {
	ctx := t.Context()
	db := cppg.New(server.CreateDatabase(t).ConfigFor("bonuses"))
	require.NoError(t, db.ConnectCtx(ctx))
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, db.MigrateTo(ctx, migrations.FS, 20261123140201))
	_, err := db.On(ctx).ExecContext(ctx, `
		INSERT INTO rule_sets (name, rules) VALUES ('urf', '{"spread":{"maxPerBox":7}}'), ('rush', '{}')`)
	require.NoError(t, err)
	require.NoError(t, db.MigrateTo(ctx, migrations.FS, 20261228153537))
	store := cprules.NewPostgresStore(db, parts.All())
	urf, err := store.Set(ctx, "urf")
	require.NoError(t, err)
	assert.EqualValues(t, 14, urf.TakePlayedSnapshot().Rules.GetSpread().GetMaxPerBox())
	assert.EqualValues(t, 2, urf.TakePlayedSnapshot().Rules.GetSpread().GetStep())
	rush, err := store.Set(ctx, "rush")
	require.NoError(t, err)
	assert.Nil(t, rush.TakeSnapshot().Rules.GetSpread())
	assert.EqualValues(t, 8, rush.TakePlayedSnapshot().Rules.GetSpread().GetMaxPerBox())
	assert.EqualValues(t, 2, rush.TakePlayedSnapshot().Rules.GetSpread().GetStep())
}

// With no planet schema to copy from, the migration seeds production's default.
func TestTheMigrationSeedsDefaultWithProductionsRules(t *testing.T) {
	db := server.OpenNewSchema(t, "bonuses", migrations.FS)

	set, err := cprules.NewPostgresStore(db, parts.All()).Set(t.Context(), cprules.Default)
	require.NoError(t, err)

	assert.True(t, proto.Equal(rules.Seeded().Rules, set.TakeSnapshot().Rules), "%v", set.TakeSnapshot().Rules)
}

func TestASetKeptWithTheBoxesHalfStillPlaysItsOwnHalf(t *testing.T) {
	db := server.OpenNewSchema(t, "bonuses", migrations.FS)
	_, err := db.On(t.Context()).ExecContext(t.Context(), `INSERT INTO rule_sets (name, rules) VALUES ('frozen',
		'{"frozen": true, "boxes": {"minInterval": "20s"}, "missRetry": "30s", "shield": {"minPerBox": 7}}')`)
	require.NoError(t, err)

	set, err := cprules.NewPostgresStore(db, parts.All()).Set(t.Context(), "frozen")
	require.NoError(t, err)

	inForce := cprules.NewInForce[*bonusesv1.Rules](cptime.SystemClock{})
	inForce.Enforce(set)
	assert.Equal(t, 7, cprules.Reader(inForce, bonuses.Part)().Shield.MinPerBox, "the boxes' half is read no more")
}
