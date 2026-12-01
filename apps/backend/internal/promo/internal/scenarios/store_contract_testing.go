//go:build testing

package scenarios

import (
	"time"

	"github.com/stretchr/testify/suite"
)

type StoreContractSuite struct {
	suite.Suite

	NewStore func() Store

	store Store
}

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

var contractNoon = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func (s *StoreContractSuite) TestAScenarioIsReadBackWholeAsSaved() {
	waiting := TestFlagWaiting()
	waiting.Steps[0].Words["fr"] = waiting.Steps[0].Words[English]
	s.Require().NoError(s.store.Save(s.T().Context(), Restored(waiting), contractNoon))

	read, err := s.store.Scenario(s.T().Context(), "flag-waiting")
	s.Require().NoError(err)
	s.Equal(waiting, read.TakeSnapshot())
}

func (s *StoreContractSuite) TestASaveReplacesTheScenarioOfItsNameAndTheOthersStay() {
	first, second := TestFlagWaiting(), TestFlagWaiting()
	second.Name = "a-flag-waiting"
	s.Require().NoError(s.store.Save(s.T().Context(), Restored(first), contractNoon))
	s.Require().NoError(s.store.Save(s.T().Context(), Restored(second), contractNoon))

	first.On, first.Steps = false, first.Steps[:1]
	s.Require().NoError(s.store.Save(s.T().Context(), Restored(first), contractNoon.Add(time.Hour)))

	all, err := s.store.All(s.T().Context())
	s.Require().NoError(err)
	s.Require().Len(all, 2)
	s.Equal(second, all[0].TakeSnapshot(), "by name")
	s.Equal(first, all[1].TakeSnapshot())
}

func (s *StoreContractSuite) TestAScenarioNeverSavedIsUnknown() {
	_, err := s.store.Scenario(s.T().Context(), "flag-waiting")
	s.ErrorIs(err, ErrUnknownScenario)
}
