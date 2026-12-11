//go:build testing

package reverts

import (
	"errors"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type StoreContractSuite struct {
	suite.Suite

	NewStore func() Store
	Account  func(n int) AccountID

	store Store
}

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

var contractAt = time.Date(2026, 12, 11, 17, 0, 0, 123456000, time.UTC)

func (s *StoreContractSuite) id(n int) ID {
	return ID{0: 1, 15: byte(n)}
}

func (s *StoreContractSuite) ask(n int, caller ledger.Caller, by Operator, at time.Time) Revert {
	revert := Asked(s.id(n), caller, false, by, at)
	s.Require().NoError(s.store.Add(s.T().Context(), revert))
	return revert
}

func (s *StoreContractSuite) change(n int, change func(Revert) (Revert, error)) {
	s.Require().NoError(s.store.Change(s.T().Context(), s.id(n), change))
}

func (s *StoreContractSuite) kept(n int) Snapshot {
	var seen Snapshot
	s.change(n, func(revert Revert) (Revert, error) {
		seen = revert.TakeSnapshot()
		return revert, nil
	})
	return seen
}

func (s *StoreContractSuite) next() (ID, bool) {
	id, found, err := s.store.Next(s.T().Context())
	s.Require().NoError(err)
	return id, found
}

func (s *StoreContractSuite) TestARevertIsKeptAsItWasAsked() {
	byPage := OperatorOf(s.Account(9), "")
	s.ask(1, ledger.Caller{Account: s.Account(1).String()}, byPage, contractAt)
	s.ask(2, ledger.Caller{Scope: "9.9.9.9"}, OperatorOf(cpsession.NoAccount, ""), contractAt)
	s.ask(3, ledger.Caller{Scope: "2001:db8::/64"}, OperatorOf(s.Account(9), "Claude"), contractAt)

	s.Equal(Snapshot{
		ID: s.id(1), Caller: ledger.Caller{Account: s.Account(1).String()}, By: byPage, State: Waiting,
		AskedAt: contractAt, ChangedAt: contractAt,
	}, s.kept(1))
	s.Equal(OperatorOf(cpsession.NoAccount, ""), s.kept(2).By, "a call on the console has nobody")
	s.Equal(ledger.Caller{Scope: "2001:db8::/64"}, s.kept(3).Caller)
	s.Equal(OperatorOf(s.Account(9), "Claude"), s.kept(3).By)
}

func (s *StoreContractSuite) TestAChangeKeepsTheStateAndTheCounts() {
	s.ask(1, ledger.Caller{Scope: "9.9.9.9"}, OperatorOf(s.Account(9), ""), contractAt)
	counts := Counts{Touched: 40, Held: 31, Restored: 30, Shields: 12}

	s.change(1, func(revert Revert) (Revert, error) { return revert.Taken(contractAt.Add(time.Second)) })
	s.change(1, func(revert Revert) (Revert, error) { return revert.Done(counts, contractAt.Add(time.Minute)) })

	kept := s.kept(1)
	s.Equal(Done, kept.State)
	s.Equal(counts, kept.Counts)
	s.True(contractAt.Add(time.Minute).Equal(kept.ChangedAt))
	s.True(contractAt.Equal(kept.AskedAt))
}

func (s *StoreContractSuite) TestARefusedChangeKeepsNothingAndSaysWhy() {
	s.ask(1, ledger.Caller{Scope: "9.9.9.9"}, OperatorOf(s.Account(9), ""), contractAt)
	refused := errors.New("refused")

	err := s.store.Change(s.T().Context(), s.id(1), func(revert Revert) (Revert, error) {
		taken, _ := revert.Taken(contractAt)
		return taken, refused
	})

	s.Require().ErrorIs(err, refused)
	s.Equal(Waiting, s.kept(1).State)
}

func (s *StoreContractSuite) TestAChangeOfNoRevertIsErrNoRevert() {
	err := s.store.Change(s.T().Context(), s.id(1), func(revert Revert) (Revert, error) { return revert, nil })

	s.Require().ErrorIs(err, ErrNoRevert)
}

func (s *StoreContractSuite) TestTheOldestRevertThatHasNotEndedComesNext() {
	_, found := s.next()
	s.False(found)

	s.ask(1, ledger.Caller{Scope: "1.1.1.1"}, OperatorOf(s.Account(9), ""), contractAt.Add(time.Minute))
	s.ask(2, ledger.Caller{Scope: "2.2.2.2"}, OperatorOf(s.Account(9), ""), contractAt)
	s.ask(3, ledger.Caller{Scope: "3.3.3.3"}, OperatorOf(s.Account(9), ""), contractAt)

	next, _ := s.next()
	s.Equal(s.id(2), next, "asked at the same time, the lower id first")

	s.change(2, func(revert Revert) (Revert, error) { return revert.Taken(contractAt) })
	next, _ = s.next()
	s.Equal(s.id(2), next, "a revert that runs has not ended")

	s.change(2, func(revert Revert) (Revert, error) { return revert.Failed(Counts{}, contractAt) })
	s.change(3, func(revert Revert) (Revert, error) { return revert.Taken(contractAt) })
	s.change(3, func(revert Revert) (Revert, error) { return revert.Done(Counts{}, contractAt) })
	next, _ = s.next()
	s.Equal(s.id(1), next)
}

func (s *StoreContractSuite) TestAForgottenAccountIsNamedByNoRevert() {
	gone, stays := s.Account(1), s.Account(2)
	s.ask(1, ledger.Caller{Account: gone.String()}, OperatorOf(stays, ""), contractAt)
	s.ask(2, ledger.Caller{Account: stays.String()}, OperatorOf(gone, "Claude"), contractAt)
	s.ask(3, ledger.Caller{Scope: "9.9.9.9"}, OperatorOf(stays, ""), contractAt)

	s.Require().NoError(s.store.Forget(s.T().Context(), gone))

	s.Equal(ledger.Caller{}, s.kept(1).Caller)
	s.Equal(OperatorOf(stays, ""), s.kept(1).By)
	s.Equal(ledger.Caller{Account: stays.String()}, s.kept(2).Caller)
	s.Equal(OperatorOf(cpsession.NoAccount, "Claude"), s.kept(2).By, "the app stays: it names nobody")
	s.Equal(ledger.Caller{Scope: "9.9.9.9"}, s.kept(3).Caller)
}

func (s *StoreContractSuite) TestAChangeNeverNamesAgainWhoTheStoreForgot() {
	gone := s.Account(1)
	asked := s.ask(1, ledger.Caller{Account: gone.String()}, OperatorOf(gone, ""), contractAt)

	s.Require().NoError(s.store.Forget(s.T().Context(), gone))
	s.change(1, func(Revert) (Revert, error) { return asked.Taken(contractAt) })

	kept := s.kept(1)
	s.Equal(Running, kept.State)
	s.Equal(ledger.Caller{}, kept.Caller)
	s.Equal(OperatorOf(cpsession.NoAccount, ""), kept.By)
}

func (s *StoreContractSuite) TestAnAddressIsBlankedOnceItsRevertEndedBeforeTheTime() {
	end := func(n int) {
		s.change(n, func(revert Revert) (Revert, error) { return revert.Taken(contractAt) })
		s.change(n, func(revert Revert) (Revert, error) { return revert.Done(Counts{}, contractAt) })
	}
	s.ask(1, ledger.Caller{Scope: "1.1.1.1"}, OperatorOf(s.Account(9), ""), contractAt)
	end(1)
	s.ask(2, ledger.Caller{Scope: "2.2.2.2"}, OperatorOf(s.Account(9), ""), contractAt)
	s.ask(3, ledger.Caller{Scope: "3.3.3.3"}, OperatorOf(s.Account(9), ""), contractAt.Add(time.Hour))
	end(3)
	s.ask(4, ledger.Caller{Account: s.Account(4).String()}, OperatorOf(s.Account(9), ""), contractAt)
	end(4)

	s.Require().NoError(s.store.Blank(s.T().Context(), contractAt.Add(time.Minute)))

	s.Equal(ledger.Caller{}, s.kept(1).Caller)
	s.Equal(ledger.Caller{Scope: "2.2.2.2"}, s.kept(2).Caller, "a revert that has not ended needs its address")
	s.Equal(ledger.Caller{Scope: "3.3.3.3"}, s.kept(3).Caller, "asked after the time")
	s.Equal(ledger.Caller{Account: s.Account(4).String()}, s.kept(4).Caller, "an account is no address")
	s.Equal(OperatorOf(s.Account(9), ""), s.kept(1).By)
}
