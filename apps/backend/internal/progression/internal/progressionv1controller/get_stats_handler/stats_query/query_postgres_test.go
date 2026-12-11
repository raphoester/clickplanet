package stats_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_stats_handler/stats_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/postgres_stats_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db    *cppg.Postgres
	stats *postgres_stats_store.Store
	query *stats_query.PostgresQuery
}

var (
	guest  = accounts.AccountID{15: 1}
	other  = accounts.AccountID{15: 2}
	monday = time.Date(2026, 9, 14, 20, 0, 0, 0, time.UTC)
)

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "progression", migrations.FS)
	s.stats = postgres_stats_store.New(s.db)
	s.query = stats_query.NewPostgresQuery(s.db, cptime.NewFixedClock(monday))
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) TestAnAccountThatTookNothingReadsZeros() {
	answer, err := s.query.Stats(s.T().Context(), guest)

	s.Require().NoError(err)
	s.Zero(answer.GetStats().GetTilesTaken())
	s.Zero(answer.GetStats().GetStreakCurrent())
	s.Empty(answer.GetStats().GetStreakLastDay())
}

func (s *testSuite) TestTheCallerReadsItsOwnTakes() {
	s.Require().NoError(s.stats.Record(s.T().Context(), guest, stats.Changes(
		stats.TakeAt(0, 0, monday), stats.TakeAt(1, 0, monday), stats.TakeAt(2, 0, monday),
	)))
	s.Require().NoError(s.stats.Record(s.T().Context(), other, stats.TakeAt(3, 0, monday)))

	answer, err := s.query.Stats(s.T().Context(), guest)

	s.Require().NoError(err)
	s.Equal(uint64(3), answer.GetStats().GetTilesTaken())
	s.Equal(uint32(1), answer.GetStats().GetStreakCurrent())
	s.Equal("2026-09-14", answer.GetStats().GetStreakLastDay())
}
