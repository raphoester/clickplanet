//go:build testing

package stakes

import (
	"time"

	"github.com/google/uuid"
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
	contractAt   = time.Date(2026, 12, 13, 12, 30, 0, 123456000, time.UTC)
	contractID   = ID(uuid.MustParse("5f1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e01"))
	contractNext = ID(uuid.MustParse("5f1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e02"))
	bettor       = AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e01"))
	other        = AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e02"))
)

func (s *StoreContractSuite) read(id ID) (Snapshot, bool) {
	stake, found, err := s.store.Stake(s.T().Context(), id)
	s.Require().NoError(err)
	return stake.TakeSnapshot(), found
}

func (s *StoreContractSuite) TestAStakeNeverKeptIsNotFound() {
	_, found := s.read(contractID)
	s.False(found)
}

func (s *StoreContractSuite) TestAStakeIsReadAsItWasKeptWithItsBets() {
	stake := Opened(contractID, contractAt).
		Placed(Bet{Account: bettor, Epicentre: 7, Tiles: []uint32{7, 8, 9}}, contractAt).
		Placed(Bet{Account: other, Epicentre: 3, Tiles: []uint32{}}, contractAt)
	s.Require().NoError(s.store.Save(s.T().Context(), stake))

	read, found := s.read(contractID)
	s.Require().True(found)
	s.Equal(stake.TakeSnapshot(), read)
}

func (s *StoreContractSuite) TestASettlementIsKeptWithItsWinnerAndWhatItMoved() {
	stake := Opened(contractID, contractAt).Placed(Bet{Account: bettor, Epicentre: 7, Tiles: []uint32{7}}, contractAt)
	s.Require().NoError(s.store.Save(s.T().Context(), stake))
	settled, err := stake.Settled("fr", 1, contractAt.Add(time.Minute))
	s.Require().NoError(err)
	s.Require().NoError(s.store.Save(s.T().Context(), settled))

	read, _ := s.read(contractID)
	s.Equal(settled.TakeSnapshot(), read)
}

func (s *StoreContractSuite) TestASaveKeepsTheBetsItDoesNotName() {
	s.Require().NoError(s.store.Save(s.T().Context(),
		Opened(contractID, contractAt).Placed(Bet{Account: bettor, Epicentre: 7, Tiles: []uint32{7}}, contractAt)))
	s.Require().NoError(s.store.Save(s.T().Context(),
		Opened(contractID, contractAt).Placed(Bet{Account: other, Epicentre: 3, Tiles: []uint32{3}}, contractAt)))

	read, _ := s.read(contractID)
	s.Len(read.Bets, 2)
}

func (s *StoreContractSuite) TestOnlyTheOpenStakesAreListedOpen() {
	released, err := Opened(contractNext, contractAt).Released(contractAt)
	s.Require().NoError(err)
	s.Require().NoError(s.store.Save(s.T().Context(), Opened(contractID, contractAt), released))

	open, err := s.store.Open(s.T().Context())
	s.Require().NoError(err)
	s.Require().Len(open, 1)
	s.Equal(contractID, open[0].TakeSnapshot().ID)
}
