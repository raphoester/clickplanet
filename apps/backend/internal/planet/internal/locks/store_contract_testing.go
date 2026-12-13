//go:build testing

package locks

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
	contractAt       = time.Date(2026, 12, 13, 12, 30, 0, 123456000, time.UTC)
	contractID       = ID(uuid.MustParse("5f1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e01"))
	contractNext     = ID(uuid.MustParse("5f1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e02"))
	contractTransfer = TransferID(uuid.MustParse("5f1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e03"))
	contractHolder   = AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e01"))
)

func (s *StoreContractSuite) read(id ID) (Snapshot, bool) {
	lock, found, err := s.store.Lock(s.T().Context(), id)
	s.Require().NoError(err)
	return lock.TakeSnapshot(), found
}

func (s *StoreContractSuite) TestALockNeverKeptIsNotFound() {
	_, found := s.read(contractID)
	s.False(found)
}

func (s *StoreContractSuite) TestALockIsReadAsItWasKept() {
	lock := Taken(contractID, contractHolder, contractAt)
	s.Require().NoError(s.store.Save(s.T().Context(), lock))

	read, found := s.read(contractID)
	s.Require().True(found)
	s.Equal(lock.TakeSnapshot(), read)
}

func (s *StoreContractSuite) TestAFreedLockIsKeptWithItsTime() {
	lock := Taken(contractID, contractHolder, contractAt)
	s.Require().NoError(s.store.Save(s.T().Context(), lock))
	freed := lock.Freed(contractAt.Add(time.Minute))
	s.Require().NoError(s.store.Save(s.T().Context(), freed, FreedUnseen(contractNext, contractAt)))

	read, _ := s.read(contractID)
	s.Equal(freed.TakeSnapshot(), read)
	unseen, _ := s.read(contractNext)
	s.Equal(FreedUnseen(contractNext, contractAt).TakeSnapshot(), unseen)
}

func (s *StoreContractSuite) TestOnlyTheOpenLocksAreListedOpen() {
	s.Require().NoError(s.store.Save(s.T().Context(),
		Taken(contractID, contractHolder, contractAt), Taken(contractNext, contractHolder, contractAt).Freed(contractAt)))

	open, err := s.store.Open(s.T().Context())
	s.Require().NoError(err)
	s.Require().Len(open, 1)
	s.Equal(contractID, open[0].TakeSnapshot().ID)
}

func (s *StoreContractSuite) TestATransferIsReadAsItWasKept() {
	_, found, err := s.store.Transfer(s.T().Context(), contractTransfer)
	s.Require().NoError(err)
	s.False(found)
	s.Require().NoError(s.store.SaveTransfer(s.T().Context(), Transferred(contractTransfer, 3, contractAt)))

	read, found, err := s.store.Transfer(s.T().Context(), contractTransfer)
	s.Require().NoError(err)
	s.Require().True(found)
	s.Equal(Transferred(contractTransfer, 3, contractAt).TakeSnapshot(), read.TakeSnapshot())
}
