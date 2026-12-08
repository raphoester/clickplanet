package days_played_query_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_days_played_handler/days_played_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/postgres_stats_store"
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

func (s *testSuite) TestItReadsTheDaysAnAccountPlayed() {
	ctx := s.T().Context()
	s.Require().NoError(postgres_stats_store.New(s.db).Record(ctx, ada, func(stats.Stats) stats.Stats {
		return stats.StatsSnapshot{Account: ada, DaysPlayed: 9}.Restore()
	}))

	days, err := days_played_query.NewPostgresQuery(s.db).DaysPlayed(ctx, ada)

	s.Require().NoError(err)
	s.Equal(uint64(9), days)
}

func (s *testSuite) TestAnAccountProgressionNeverSawPlayedNoDay() {
	days, err := days_played_query.NewPostgresQuery(s.db).DaysPlayed(s.T().Context(), bob)

	s.Require().NoError(err)
	s.Zero(days)
}
