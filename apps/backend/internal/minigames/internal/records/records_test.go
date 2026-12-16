package records_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db    *cppg.Postgres
	store *records.PostgresStore
}

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "minigames", migrations.FS)
	s.store = records.NewPostgresStore(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) record() records.Record {
	start := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	return records.Record{
		Match: minigame.NewMatchID(), Kind: records.Planes, Province: minigame.Province{Board: "earth-2", ID: 173},
		Seed: 1 << 63, StartedAt: start, EndedAt: start.Add(2 * time.Minute),
		Ranking: minigame.Ranking{
			{Country: "fr", Tiles: 2000, Kills: 3, Deaths: 1},
			{Country: "de", Tiles: 1600, Kills: 1, Deaths: 3},
		},
	}
}

func (s *testSuite) TestARankingReadsBackInItsOrder() {
	record := s.record()

	s.Require().NoError(s.store.Record(s.T().Context(), record))

	ranking, err := s.store.Ranking(s.T().Context(), record.Match)
	s.Require().NoError(err)
	s.Equal(record.Ranking, ranking)
}

func (s *testSuite) TestRecordingTwiceKeepsTheFirst() {
	record := s.record()
	s.Require().NoError(s.store.Record(s.T().Context(), record))
	again := record
	again.Ranking = minigame.Ranking{record.Ranking[1], record.Ranking[0]}

	s.Require().NoError(s.store.Record(s.T().Context(), again))

	ranking, err := s.store.Ranking(s.T().Context(), record.Match)
	s.Require().NoError(err)
	s.Equal(record.Ranking, ranking)
}

func (s *testSuite) TestALoopMatchIsRecordedAsALoopMatch() {
	record := s.record()
	record.Kind = records.Loops

	s.Require().NoError(s.store.Record(s.T().Context(), record))

	ranking, err := s.store.Ranking(s.T().Context(), record.Match)
	s.Require().NoError(err)
	s.Equal(record.Ranking, ranking)
}

func (s *testSuite) TestFlagChaseKeepsItsPossessionAndTieBreaks() {
	record := s.record()
	record.Kind = records.Flags
	record.Ranking = minigame.Ranking{
		{Country: "fr", Tiles: 1800, Kills: 600, Deaths: 10},
		{Country: "de", Tiles: 1800, Kills: 600, Deaths: 8},
	}

	s.Require().NoError(s.store.Record(s.T().Context(), record))

	ranking, err := s.store.Ranking(s.T().Context(), record.Match)
	s.Require().NoError(err)
	s.Equal(record.Ranking, ranking)
}
