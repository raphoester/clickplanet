package postgres_front_store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/postgres_front_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	fronts.StoreContractSuite
	db *cppg.Postgres
}

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "progression", migrations.FS)
	store := postgres_front_store.New(s.db)
	s.NewStore = func() fronts.Store { return store }
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
	s.StoreContractSuite.SetupTest()
}

func (s *testSuite) TestATakeCountedBeforeTheSettledTimeLeavesTheTable() {
	ada := accounts.AccountID{15: 1}
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	takes := fronts.Takes{Flag: "fr", From: map[fronts.Country]uint32{"de": 1}}
	store := s.NewStore()
	s.Require().NoError(store.Record(s.T().Context(), ada, fronts.Counting(
		fronts.Taken{Part: fronts.Part{Position: 1}, At: at, Takes: takes},
		fronts.Taken{Part: fronts.Part{Position: 2}, At: at.Add(time.Hour), Takes: takes},
	)))
	s.Require().NoError(store.Record(s.T().Context(), ada, fronts.Counting(
		fronts.Taken{Part: fronts.Part{Position: 3}, At: at.Add(fronts.Window + time.Minute), Takes: takes},
	)))

	var kept []int64
	rows, err := s.db.On(s.T().Context()).QueryContext(s.T().Context(), `SELECT position FROM front_takes ORDER BY position`)
	s.Require().NoError(err)
	defer func() { s.Require().NoError(rows.Close()) }()
	for rows.Next() {
		var position int64
		s.Require().NoError(rows.Scan(&position))
		kept = append(kept, position)
	}
	s.Require().NoError(rows.Err())
	s.Equal([]int64{2, 3}, kept)
}
