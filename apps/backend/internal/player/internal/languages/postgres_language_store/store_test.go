package postgres_language_store_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages/postgres_language_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	languages.StoreContractSuite

	db *cppg.Postgres
}

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "player", migrations.FS)
	store := postgres_language_store.New(s.db)
	s.NewStore = func() languages.Store { return store }
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
	s.StoreContractSuite.SetupTest()
}

func (s *testSuite) TestTheTableKeepsExactlyThePagesLanguages() {
	rows, err := s.db.On(s.T().Context()).QueryContext(s.T().Context(),
		`SELECT unnest(enum_range(NULL::language_tag))::text`)
	s.Require().NoError(err)
	defer func() { _ = rows.Close() }()
	var kept []languages.Tag
	for rows.Next() {
		var tag languages.Tag
		s.Require().NoError(rows.Scan(&tag))
		kept = append(kept, tag)
	}
	s.Require().NoError(rows.Err())

	s.Equal(languages.Tags(), kept)
}
