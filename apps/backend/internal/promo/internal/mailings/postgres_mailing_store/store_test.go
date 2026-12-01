package postgres_mailing_store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings/postgres_mailing_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/postgres_scenario_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences/postgres_sequence_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	mailings.StoreContractSuite

	db *cppg.Postgres
}

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "promo", migrations.FS)
	s.NewStore = func() mailings.Store { return postgres_mailing_store.New(s.db) }
	s.Keep = func(sequence sequences.Sequence) {
		s.Require().NoError(postgres_sequence_store.New(s.db).Save(s.T().Context(), sequence))
	}
}

// A mailing is of a sequence, in a scenario, that the store keeps.
func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
	scenarioStore := postgres_scenario_store.New(s.db)
	for _, name := range []scenarios.Name{"flag-waiting", "flag-waiting-again"} {
		scenario := scenarios.TestFlagWaiting()
		scenario.Name = name
		s.Require().NoError(scenarioStore.Save(s.T().Context(), scenarios.Restored(scenario), time.Now()))
	}
	s.StoreContractSuite.SetupTest()
}
