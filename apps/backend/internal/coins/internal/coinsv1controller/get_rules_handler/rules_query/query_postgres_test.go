package rules_query_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_rules_handler/rules_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheRulesAreTheDocumentKept(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)

	answer, err := rules_query.NewPostgresQuery(db).Rules(t.Context())
	require.NoError(t, err)

	want := rates.Seeded()
	want.Bonuses = offers.Seeded()
	want.FlagTime = flagtime.Seeded()
	assert.True(t, proto.Equal(want, answer.GetRules()), "%v", answer.GetRules())
}
