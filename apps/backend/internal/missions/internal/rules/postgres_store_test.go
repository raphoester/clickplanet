package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/rules/parts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "missions", migrations.FS)

	suite.Run(t, &cprules.StoreContractSuite[*missionsv1.Rules]{
		NewStore: func() cprules.Store[*missionsv1.Rules] {
			require.NoError(t, db.Purge(t.Context()))
			return cprules.NewPostgresStore(db, parts.All())
		},
		Parts:   parts.All(),
		Default: rules.Seeded(),
		Rush: func() *missionsv1.Rules {
			return &missionsv1.Rules{MaxDonePerDay: proto.Uint32(10)}
		},
		Other: func() *missionsv1.Rules {
			return &missionsv1.Rules{Open: proto.Uint32(1)}
		},
	})
}

func TestASetThatTurnsTheMissionsOffIsReadOffWithDefaultsCap(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "missions", migrations.FS)
	_, err := db.On(t.Context()).ExecContext(t.Context(), `INSERT INTO rule_sets (name, rules) VALUES ('battle', '{"off": true}')`)
	require.NoError(t, err)

	set, err := cprules.NewPostgresStore(db, parts.All()).Set(t.Context(), "battle")
	require.NoError(t, err)

	inForce := cprules.NewInForce[*missionsv1.Rules](cptime.SystemClock{})
	inForce.Enforce(set)
	assert.Equal(t, missions.Rules{Off: true, MaxDonePerDay: 5, Open: 3}, cprules.Reader(inForce, missions.Part)())
}
