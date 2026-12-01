//go:build testing

package sequences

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

var (
	contractNoon = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	contractAda  = AccountID{15: 1}
	contractBob  = AccountID{15: 2}
)

// The scenario every sequence of the contract is in: its store must keep it.
const ContractScenario = "flag-waiting"

func (s *StoreContractSuite) started(id byte, account AccountID) Sequence {
	return Start(SequenceID{15: id}, account, ContractScenario, contractNoon.Add(-time.Hour), contractNoon)
}

func (s *StoreContractSuite) TestASequenceRunsAsSavedUntilItEnds() {
	first := s.started(1, contractAda)
	s.Require().NoError(s.store.Save(s.T().Context(), first))
	moved := first.Moved(contractNoon.Add(time.Hour), 2)
	s.Require().NoError(s.store.Save(s.T().Context(), moved))
	s.Require().NoError(s.store.Save(s.T().Context(), s.started(2, contractBob)))

	running, err := s.store.Running(s.T().Context())
	s.Require().NoError(err)
	s.Require().Len(running, 2)
	s.Equal(moved.TakeSnapshot(), running[0].TakeSnapshot(), "its step and its wait's start as saved last")

	s.Require().NoError(s.store.Save(s.T().Context(), moved.Moved(contractNoon.Add(2*time.Hour), 2)))
	running, err = s.store.Running(s.T().Context())
	s.Require().NoError(err)
	s.Require().Len(running, 1, "finished")
	s.Equal(contractBob, running[0].Account())
}

func (s *StoreContractSuite) TestOneSequenceOfAnAccountAndScenarioRunsAtATime() {
	s.Require().NoError(s.store.Save(s.T().Context(), s.started(1, contractAda)))
	s.Require().ErrorIs(s.store.Save(s.T().Context(), s.started(2, contractAda)), ErrRunning)

	s.Require().NoError(s.store.Save(s.T().Context(), s.started(1, contractAda).Closed(Left, contractNoon)))
	s.Require().NoError(s.store.Save(s.T().Context(), s.started(2, contractAda)), "once the first ended")
}

func (s *StoreContractSuite) TestTheLastEndOfEachEntryIsItsLatest() {
	entry := Entry{Account: contractAda, Scenario: ContractScenario}
	s.Require().NoError(s.store.Save(s.T().Context(), s.started(1, contractAda).Closed(Left, contractNoon)))
	s.Require().NoError(s.store.Save(s.T().Context(),
		s.started(2, contractAda).Closed(Finished, contractNoon.Add(48*time.Hour))))
	s.Require().NoError(s.store.Save(s.T().Context(), s.started(3, contractAda)))
	s.Require().NoError(s.store.Save(s.T().Context(), s.started(4, contractBob)))

	last, err := s.store.LastEnded(s.T().Context())
	s.Require().NoError(err)
	s.Require().Len(last, 1, "bob's runs")
	s.True(last[entry].Equal(contractNoon.Add(48 * time.Hour)))
}

func (s *StoreContractSuite) TestAForgottenAccountLeavesNoSequence() {
	s.Require().NoError(s.store.Save(s.T().Context(), s.started(1, contractAda)))
	s.Require().NoError(s.store.Save(s.T().Context(), s.started(2, contractAda).Closed(Left, contractNoon)))
	s.Require().NoError(s.store.Save(s.T().Context(), s.started(3, contractBob)))

	s.Require().NoError(s.store.Forget(s.T().Context(), contractAda))
	s.Require().NoError(s.store.Forget(s.T().Context(), contractAda), "forgotten twice")

	running, err := s.store.Running(s.T().Context())
	s.Require().NoError(err)
	s.Require().Len(running, 1)
	s.Equal(contractBob, running[0].Account())
	last, err := s.store.LastEnded(s.T().Context())
	s.Require().NoError(err)
	s.Empty(last)
}
