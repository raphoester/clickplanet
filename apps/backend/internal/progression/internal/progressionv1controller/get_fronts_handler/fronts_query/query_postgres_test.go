package fronts_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/postgres_front_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_fronts_handler/fronts_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db    *cppg.Postgres
	store *postgres_front_store.Store
}

var (
	ada = accounts.AccountID{15: 1}
	bob = accounts.AccountID{15: 2}
	at  = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
)

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "progression", migrations.FS)
	s.store = postgres_front_store.New(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) took(account accounts.AccountID, position fronts.Position, flag fronts.Country, from map[fronts.Country]uint32) {
	s.Require().NoError(s.store.Record(s.T().Context(), account, fronts.Counting(fronts.Taken{
		Part: fronts.Part{Position: position}, At: at, Takes: fronts.Takes{Flag: flag, From: from},
	})))
}

func (s *testSuite) fronts(account accounts.AccountID) *progressionv1.GetFrontsResponse {
	answer, err := fronts_query.NewPostgresQuery(s.db).Fronts(s.T().Context(), account)
	s.Require().NoError(err)
	return answer
}

func (s *testSuite) TestEachFrontIsItsCountriesMostTilesFirstThenByCountry() {
	s.took(ada, 1, "fr", map[fronts.Country]uint32{"de": 3, "es": 3, fronts.Nobody: 2})
	s.took(ada, 2, "it", map[fronts.Country]uint32{"fr": 1})
	s.took(bob, 3, "de", map[fronts.Country]uint32{"fr": 9})

	s.True(proto.Equal(&progressionv1.GetFrontsResponse{
		PlaysFor:     []*progressionv1.CountryTiles{{CountryId: "fr", Tiles: 8}, {CountryId: "it", Tiles: 1}},
		PlaysAgainst: []*progressionv1.CountryTiles{{CountryId: "de", Tiles: 3}, {CountryId: "es", Tiles: 3}, {CountryId: "fr", Tiles: 1}},
	}, s.fronts(ada)), "%v", s.fronts(ada))
}

func (s *testSuite) TestACountryWithNoTileOrARevertAheadOfItsTakesIsNotShown() {
	s.took(ada, 1, "fr", map[fronts.Country]uint32{"de": 1})
	s.Require().NoError(s.store.Record(s.T().Context(), ada, fronts.Forgetting(
		fronts.Forgotten{Position: 1, Takes: fronts.Takes{Flag: "fr", From: map[fronts.Country]uint32{"de": 1}}},
		fronts.Forgotten{Position: 2, Takes: fronts.Takes{Flag: "it", From: map[fronts.Country]uint32{"es": 4}}},
	)))

	s.True(proto.Equal(&progressionv1.GetFrontsResponse{}, s.fronts(ada)), "%v", s.fronts(ada))
	s.True(proto.Equal(&progressionv1.GetFrontsResponse{}, s.fronts(bob)))
}
