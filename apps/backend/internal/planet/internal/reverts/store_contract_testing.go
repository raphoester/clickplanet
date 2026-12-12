//go:build testing

package reverts

import (
	"context"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type InspectableStore interface {
	Store
	Get(ctx context.Context, id ID) (Revert, error)
}

type StoreContractSuite struct {
	suite.Suite

	NewStore func() InspectableStore
	Account  func(n int) AccountID

	store InspectableStore
}

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

var contractAt = time.Date(2026, 12, 11, 17, 0, 0, 123456000, time.UTC)

func (s *StoreContractSuite) id(n int) ID {
	return ID{0: 1, 15: byte(n)}
}

func (s *StoreContractSuite) ask(n int, caller ledger.Caller, by Operator, at time.Time) {
	revert := Asked(s.id(n), caller, false, by, at)
	s.Require().NoError(s.store.Add(s.T().Context(), revert))
}

func (s *StoreContractSuite) kept(n int) Snapshot {
	revert, err := s.store.Get(s.T().Context(), s.id(n))
	s.Require().NoError(err)
	return revert.TakeSnapshot()
}

func (s *StoreContractSuite) claim(n int) Revert {
	revert, found, err := s.store.Claim(s.T().Context(), contractAt.Add(time.Second))
	s.Require().NoError(err)
	s.Require().True(found)
	s.Require().Equal(s.id(n), revert.TakeSnapshot().ID)
	s.Require().Equal(Running, revert.TakeSnapshot().State)
	return revert
}

func (s *StoreContractSuite) finish(taken Revert, counts Counts) Revert {
	result, err := taken.Done(counts, contractAt.Add(time.Minute))
	s.Require().NoError(err)
	ended, err := s.store.Finish(s.T().Context(), result)
	s.Require().NoError(err)
	return ended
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

func (s *StoreContractSuite) TestAResultCanBeRetriedAfterALostAnswerButCannotBeReplaced() {
	ctx := s.T().Context()
	s.ask(1, ledger.Caller{Scope: "9.9.9.9"}, OperatorOf(s.Account(9), ""), contractAt)
	counts := Counts{Touched: 40, Held: 31, Restored: 30, Shields: 12}
	taken := s.claim(1)
	result, err := taken.Done(counts, contractAt.Add(789*time.Nanosecond))
	s.Require().NoError(err)
	ended, err := s.store.Finish(ctx, result)
	s.Require().NoError(err)
	retried, err := s.store.Finish(ctx, result)
	s.Require().NoError(err)
	s.Equal(ended, retried)

	other, err := taken.Failed(Counts{}, contractAt.Add(time.Hour))
	s.Require().NoError(err)
	_, err = s.store.Finish(ctx, other)
	s.Require().ErrorIs(err, ErrNotRunning)

	kept := s.kept(1)
	s.Equal(Done, kept.State)
	s.Equal(counts, kept.Counts)
	s.True(contractAt.Equal(kept.ChangedAt.Truncate(time.Microsecond)))
	s.True(contractAt.Equal(kept.AskedAt))
}

func (s *StoreContractSuite) TestClaimsTakeOnlyWaitingJobsInOrder() {
	ctx := s.T().Context()
	_, found, err := s.store.Claim(ctx, contractAt)
	s.Require().NoError(err)
	s.False(found)

	s.ask(1, ledger.Caller{Scope: "1.1.1.1"}, OperatorOf(s.Account(9), ""), contractAt.Add(time.Minute))
	s.ask(3, ledger.Caller{Scope: "3.3.3.3"}, OperatorOf(s.Account(9), ""), contractAt)
	s.ask(2, ledger.Caller{Scope: "2.2.2.2"}, OperatorOf(s.Account(9), ""), contractAt)

	first := s.claim(2)
	s.finish(s.claim(3), Counts{})
	s.Equal(Running, s.kept(2).State, "a claim never retires a running job")
	stopped, found, err := s.store.StopRunning(ctx, contractAt.Add(time.Hour))
	s.Require().NoError(err)
	s.True(found)
	s.Equal(first.TakeSnapshot().ID, stopped.TakeSnapshot().ID)
	s.Equal(Stopped, s.kept(2).State)
	_, found, err = s.store.StopRunning(ctx, contractAt)
	s.Require().NoError(err)
	s.False(found)
	s.claim(1)
	_, found, err = s.store.Claim(ctx, contractAt)
	s.Require().NoError(err)
	s.False(found)
}

func (s *StoreContractSuite) TestConcurrentClaimsCanTakeAJobOnlyOnce() {
	ctx := s.T().Context()
	s.ask(1, ledger.Caller{Scope: "1.1.1.1"}, Operator{}, contractAt)
	type result struct {
		found bool
		err   error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for range 2 {
		go func() {
			<-start
			_, found, err := s.store.Claim(ctx, contractAt)
			results <- result{found, err}
		}()
	}
	close(start)
	a, b := <-results, <-results
	s.Require().NoError(a.err)
	s.Require().NoError(b.err)
	s.NotEqual(a.found, b.found)
	s.Equal(Running, s.kept(1).State)
}

func (s *StoreContractSuite) TestAClaimLostBeforeWorkStartsCanBeReleased() {
	ctx := s.T().Context()
	s.ask(1, ledger.Caller{Scope: "1.1.1.1"}, Operator{}, contractAt)
	s.claim(1)
	released, found, err := s.store.ReleaseClaim(ctx, contractAt.Add(time.Minute))
	s.Require().NoError(err)
	s.True(found)
	s.Equal(Waiting, released.TakeSnapshot().State)
	s.claim(1)
}

func (s *StoreContractSuite) TestAnInterruptedJobGoesBackToTheHeadOfTheQueue() {
	s.ask(1, ledger.Caller{Scope: "1.1.1.1"}, Operator{}, contractAt)
	s.ask(2, ledger.Caller{Scope: "2.2.2.2"}, Operator{}, contractAt.Add(time.Minute))
	interrupted, err := s.claim(1).Interrupted(contractAt.Add(time.Hour))
	s.Require().NoError(err)
	_, err = s.store.Finish(s.T().Context(), interrupted)
	s.Require().NoError(err)
	s.claim(1)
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

func (s *StoreContractSuite) TestAFinishNeverNamesAgainWhoTheStoreForgot() {
	gone := s.Account(1)
	s.ask(1, ledger.Caller{Account: gone.String()}, OperatorOf(gone, ""), contractAt)
	taken := s.claim(1)

	s.Require().NoError(s.store.Forget(s.T().Context(), gone))
	ended := s.finish(taken, Counts{})

	kept := s.kept(1)
	s.Equal(ended.TakeSnapshot(), kept)
	s.Equal(Done, kept.State)
	s.Equal(ledger.Caller{}, kept.Caller)
	s.Equal(OperatorOf(cpsession.NoAccount, ""), kept.By)
}

func (s *StoreContractSuite) TestAnAddressIsBlankedOnceItsRevertEndedBeforeTheTime() {
	s.ask(1, ledger.Caller{Scope: "1.1.1.1"}, OperatorOf(s.Account(9), ""), contractAt)
	s.finish(s.claim(1), Counts{})
	s.ask(3, ledger.Caller{Scope: "3.3.3.3"}, OperatorOf(s.Account(9), ""), contractAt.Add(time.Hour))
	s.finish(s.claim(3), Counts{})
	s.ask(4, ledger.Caller{Account: s.Account(4).String()}, OperatorOf(s.Account(9), ""), contractAt)
	s.finish(s.claim(4), Counts{})
	s.ask(2, ledger.Caller{Scope: "2.2.2.2"}, OperatorOf(s.Account(9), ""), contractAt)

	s.Require().NoError(s.store.Blank(s.T().Context(), contractAt.Add(time.Minute)))

	s.Equal(ledger.Caller{}, s.kept(1).Caller)
	s.Equal(ledger.Caller{Scope: "2.2.2.2"}, s.kept(2).Caller, "a revert that has not ended needs its address")
	s.Equal(ledger.Caller{Scope: "3.3.3.3"}, s.kept(3).Caller, "asked after the time")
	s.Equal(ledger.Caller{Account: s.Account(4).String()}, s.kept(4).Caller, "an account is no address")
	s.Equal(OperatorOf(s.Account(9), ""), s.kept(1).By)
}
