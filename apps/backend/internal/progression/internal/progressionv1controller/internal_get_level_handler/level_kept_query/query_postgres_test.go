package level_kept_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/postgres_level_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_level_handler/level_kept_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db *cppg.Postgres
}

var (
	ada = accounts.AccountID{15: 1}
	bob = accounts.AccountID{15: 2}
)

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "progression", migrations.FS)
}

func (s *testSuite) TestItReadsTheLevelKept() {
	ctx := s.T().Context()
	_, err := postgres_level_store.New(s.db).Raise(ctx, ada, 12, time.Now())
	s.Require().NoError(err)

	level, err := level_kept_query.NewPostgresQuery(s.db).LevelKept(ctx, ada)

	s.Require().NoError(err)
	s.Equal(uint32(12), level)
}

func (s *testSuite) TestAnAccountWithNoLevelHasNone() {
	level, err := level_kept_query.NewPostgresQuery(s.db).LevelKept(s.T().Context(), bob)

	s.Require().NoError(err)
	s.Zero(level)
}
