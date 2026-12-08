//go:build testing

package moves

import (
	"errors"
	"time"

	"github.com/stretchr/testify/suite"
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

var contractAt = time.Date(2026, 12, 1, 10, 30, 0, 123456000, time.UTC)

func (s *StoreContractSuite) offer(account AccountID, flag string, at time.Time) {
	s.Require().NoError(s.store.Change(s.T().Context(), account, flag, func(offer Offer) (Offer, error) {
		return offer.Offered(account, flag, at), nil
	}))
}

func (s *StoreContractSuite) kept(account AccountID, flag string) Snapshot {
	var seen Snapshot
	s.Require().NoError(s.store.Change(s.T().Context(), account, flag, func(offer Offer) (Offer, error) {
		seen = offer.TakeSnapshot()
		return offer, nil
	}))
	return seen
}

func (s *StoreContractSuite) TestAnOfferNeverMadeIsTheZeroOffer() {
	s.Equal(Snapshot{}, s.kept(s.Account(1), "r-0000000001"))
	_, err := s.store.Waiting(s.T().Context(), s.Account(1))
	s.Require().ErrorIs(err, ErrNoOffer)
}

func (s *StoreContractSuite) TestAnOfferIsKeptOncePerAccountAndFlag() {
	s.offer(s.Account(1), "r-0000000001", contractAt)
	s.offer(s.Account(1), "r-0000000001", contractAt.Add(time.Hour))

	kept := s.kept(s.Account(1), "r-0000000001")
	s.Equal(Waiting, kept.State)
	s.True(contractAt.Equal(kept.DecidedAt), "told again, offered once")
	s.Equal(Snapshot{}, s.kept(s.Account(2), "r-0000000001"))
}

func (s *StoreContractSuite) TestTheOldestOfferThatWaitsComesFirst() {
	s.offer(s.Account(1), "r-0000000002", contractAt.Add(time.Minute))
	s.offer(s.Account(1), "r-0000000001", contractAt)
	s.offer(s.Account(2), "r-0000000003", contractAt.Add(-time.Hour))

	waiting, err := s.store.Waiting(s.T().Context(), s.Account(1))
	s.Require().NoError(err)
	s.Equal("r-0000000001", waiting.TakeSnapshot().Flag)

	s.Require().NoError(s.store.Change(s.T().Context(), s.Account(1), "r-0000000001", func(offer Offer) (Offer, error) {
		return offer.MovedAt(contractAt.Add(2 * time.Minute))
	}))
	waiting, err = s.store.Waiting(s.T().Context(), s.Account(1))
	s.Require().NoError(err)
	s.Equal("r-0000000002", waiting.TakeSnapshot().Flag, "an answered offer waits no more")
	moved := s.kept(s.Account(1), "r-0000000001")
	s.Equal(Moved, moved.State)
	s.True(contractAt.Add(2 * time.Minute).Equal(moved.DecidedAt))
}

func (s *StoreContractSuite) TestARefusedChangeKeepsNothingAndSaysWhy() {
	s.offer(s.Account(1), "r-0000000001", contractAt)
	refused := errors.New("refused")

	err := s.store.Change(s.T().Context(), s.Account(1), "r-0000000001", func(offer Offer) (Offer, error) {
		moved, _ := offer.MovedAt(contractAt)
		return moved, refused
	})

	s.Require().ErrorIs(err, refused)
	s.Equal(Waiting, s.kept(s.Account(1), "r-0000000001").State)
}
