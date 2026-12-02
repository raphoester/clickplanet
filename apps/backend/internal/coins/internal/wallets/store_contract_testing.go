//go:build testing

package wallets

import (
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
)

type StoreContractSuite struct {
	suite.Suite

	NewStore func() Store
}

var (
	contractAccount = AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	contractAt      = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
)

func contractRules() rates.Rates {
	return rates.Rates{"take_for": {Coins: 1, Per: 10}, "catch_boxes": {Coins: 10, Per: 1}}
}

func (s *StoreContractSuite) TestAnAccountWithNoWalletHasAnEmptyOne() {
	store := s.NewStore()

	wallet, err := store.Wallet(s.T().Context(), contractAccount)
	s.Require().NoError(err)

	s.Equal(Snapshot{Account: contractAccount, Paid: map[rates.Kind]uint64{}}, wallet.TakeSnapshot())
}

func (s *StoreContractSuite) TestASavedWalletIsReadBack() {
	store := s.NewStore()
	paid, entries, _, err := New(contractAccount).Paid(MissionsDone{DoneInAll: 2, Goals: map[rates.Kind]uint64{"take_for": 180, "catch_boxes": 4}}, contractRules(), contractAt)
	s.Require().NoError(err)

	s.Require().NoError(store.Save(s.T().Context(), paid, entries...))

	kept, err := store.Wallet(s.T().Context(), contractAccount)
	s.Require().NoError(err)
	s.Equal(Snapshot{Account: contractAccount, Balance: 58, Paid: map[rates.Kind]uint64{"take_for": 180, "catch_boxes": 4}}, kept.TakeSnapshot())
}

func (s *StoreContractSuite) TestAnEntryKeptAlreadyWritesNothing() {
	store := s.NewStore()
	done := MissionsDone{DoneInAll: 1, Goals: map[rates.Kind]uint64{"catch_boxes": 3}}
	paid, entries, _, err := New(contractAccount).Paid(done, contractRules(), contractAt)
	s.Require().NoError(err)
	s.Require().NoError(store.Save(s.T().Context(), paid, entries...))

	again, _, _, err := paid.Paid(MissionsDone{DoneInAll: 1, Goals: map[rates.Kind]uint64{"catch_boxes": 5}}, contractRules(), contractAt)
	s.Require().NoError(err)
	s.Require().ErrorIs(store.Save(s.T().Context(), again, entries...), ErrEntryKept)

	kept, err := store.Wallet(s.T().Context(), contractAccount)
	s.Require().NoError(err)
	s.Equal(paid.TakeSnapshot(), kept.TakeSnapshot())
}

func (s *StoreContractSuite) TestAWalletIsSavedWithNoEntry() {
	store := s.NewStore()
	paid, entries, changed, err := New(contractAccount).Paid(MissionsDone{DoneInAll: 1, Goals: map[rates.Kind]uint64{"take_for": 5}}, contractRules(), contractAt)
	s.Require().NoError(err)
	s.Require().True(changed)
	s.Require().Empty(entries)

	s.Require().NoError(store.Save(s.T().Context(), paid))

	kept, err := store.Wallet(s.T().Context(), contractAccount)
	s.Require().NoError(err)
	s.Equal(map[rates.Kind]uint64{"take_for": 5}, kept.TakeSnapshot().Paid)
}

func (s *StoreContractSuite) TestEveryKindOfMissionCoinsIsKept() {
	store := s.NewStore()
	goals := map[rates.Kind]uint64{}
	rated := rates.Rates{}
	fields := (&coinsv1.MissionCoins{}).ProtoReflect().Descriptor().Fields()
	for i := range fields.Len() {
		goals[rates.KindOf(fields.Get(i))] = uint64(i + 1)
		rated[rates.KindOf(fields.Get(i))] = rates.Rate{Coins: 1, Per: 1}
	}
	paid, entries, _, err := New(contractAccount).Paid(MissionsDone{DoneInAll: 9, Goals: goals}, rated, contractAt)
	s.Require().NoError(err)

	s.Require().NoError(store.Save(s.T().Context(), paid, entries...))

	kept, err := store.Wallet(s.T().Context(), contractAccount)
	s.Require().NoError(err)
	s.Equal(goals, kept.TakeSnapshot().Paid)
}

func (s *StoreContractSuite) TestAnOperatorsEntryIsKept() {
	store := s.NewStore()
	by := Operator{Account: AccountID(uuid.MustParse("9a1d2c3b-4e5f-4a6b-8c7d-0e1f2a3b4c5d")), Client: "Claude"}
	granted, entry, err := New(contractAccount).Granted(EntryID(uuid.New()), 40, by, "a bug ate them", contractAt)
	s.Require().NoError(err)

	s.Require().NoError(store.Save(s.T().Context(), granted, entry))

	kept, err := store.Wallet(s.T().Context(), contractAccount)
	s.Require().NoError(err)
	s.Equal(uint64(40), kept.TakeSnapshot().Balance)
}

func (s *StoreContractSuite) TestAForgottenAccountHasAnEmptyWallet() {
	store := s.NewStore()
	granted, entry, err := New(contractAccount).Granted(EntryID(uuid.New()), 40, Operator{}, "a bug ate them", contractAt)
	s.Require().NoError(err)
	s.Require().NoError(store.Save(s.T().Context(), granted, entry))

	s.Require().NoError(store.Forget(s.T().Context(), contractAccount))

	kept, err := store.Wallet(s.T().Context(), contractAccount)
	s.Require().NoError(err)
	s.Equal(Snapshot{Account: contractAccount, Paid: map[rates.Kind]uint64{}}, kept.TakeSnapshot())
}
