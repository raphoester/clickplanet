package takes_by_country_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_takes_by_country_handler/takes_by_country_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db         *cppg.Postgres
	projection *takes_by_country.PostgresProjection
}

var (
	ada = accounts.AccountID{15: 1}
	bob = accounts.AccountID{15: 2}
	at  = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
)

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "progression", migrations.FS)
	s.projection = takes_by_country.NewPostgresProjection(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) took(
	account accounts.AccountID, position takes_by_country.Position, flag takes_by_country.Country, from map[takes_by_country.Country]uint32,
) {
	s.Require().NoError(s.projection.Count(s.T().Context(), account, []takes_by_country.Take{
		{Position: position, At: at, Takes: takes_by_country.Takes{Flag: flag, From: from}},
	}))
}

func (s *testSuite) taken(account accounts.AccountID) *progressionv1.GetTakesByCountryResponse {
	answer, err := takes_by_country_query.NewPostgresQuery(s.db).TakesByCountry(s.T().Context(), account)
	s.Require().NoError(err)
	return answer
}

func (s *testSuite) TestEachSideIsItsCountriesMostTilesFirstThenByCountry() {
	s.took(ada, 1, "fr", map[takes_by_country.Country]uint32{"de": 3, "es": 3, takes_by_country.Nobody: 2})
	s.took(ada, 2, "it", map[takes_by_country.Country]uint32{"fr": 1})
	s.took(bob, 3, "de", map[takes_by_country.Country]uint32{"fr": 9})

	s.True(proto.Equal(&progressionv1.GetTakesByCountryResponse{
		PlaysFor:     []*progressionv1.CountryTiles{{CountryId: "fr", Tiles: 8}, {CountryId: "it", Tiles: 1}},
		PlaysAgainst: []*progressionv1.CountryTiles{{CountryId: "de", Tiles: 3}, {CountryId: "es", Tiles: 3}, {CountryId: "fr", Tiles: 1}},
	}, s.taken(ada)), "%v", s.taken(ada))
}

func (s *testSuite) TestACountryWithNoTileOrARevertAheadOfItsTakesIsNotShown() {
	s.took(ada, 1, "fr", map[takes_by_country.Country]uint32{"de": 1})
	s.Require().NoError(s.projection.TakeOff(s.T().Context(), ada, []takes_by_country.Forgotten{
		{Position: 1, Takes: takes_by_country.Takes{Flag: "fr", From: map[takes_by_country.Country]uint32{"de": 1}}},
		{Position: 2, Takes: takes_by_country.Takes{Flag: "it", From: map[takes_by_country.Country]uint32{"es": 4}}},
	}))

	s.True(proto.Equal(&progressionv1.GetTakesByCountryResponse{}, s.taken(ada)), "%v", s.taken(ada))
	s.True(proto.Equal(&progressionv1.GetTakesByCountryResponse{}, s.taken(bob)))
}
