//go:build testing

package charges

import (
	"errors"
	"sync"

	"github.com/stretchr/testify/suite"
)

type StoreContractSuite struct {
	suite.Suite

	NewStore func() Store
	Holder   func(n int) Holder

	store Store
}

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

func (s *StoreContractSuite) keep(holder Holder, kept Held) {
	s.Require().NoError(s.store.Change(s.T().Context(), holder, func(Held) (Held, error) { return kept, nil }))
}

func (s *StoreContractSuite) held(holder Holder) Held {
	held, err := s.store.Held(s.T().Context(), holder)
	s.Require().NoError(err)
	return held
}

func (s *StoreContractSuite) TestEveryChargeIsKeptAndEachHolderHasItsOwn() {
	full := Held{Refills: 2, Bombs: 3, Enclosures: 3, SpreadClicks: 8, Shields: 30, Viruses: 2, Mines: 3, Rallies: 1, Traps: 2}
	s.keep(s.Holder(1), full)
	s.keep(s.Holder(2), Held{Shields: 1})

	s.Equal(full, s.held(s.Holder(1)))
	s.Equal(Held{Shields: 1}, s.held(s.Holder(2)))
	s.Equal(Held{}, s.held(s.Holder(3)), "a holder never changed holds nothing")
}

func (s *StoreContractSuite) TestAHandSpentToNothingHoldsNothing() {
	s.keep(s.Holder(1), Held{Bombs: 1})

	s.keep(s.Holder(1), Held{})

	s.Equal(Held{}, s.held(s.Holder(1)))
}

func (s *StoreContractSuite) TestTheLastChargeSpentLeavesTheSpaceForEveryKind() {
	wallet := NewCharges(s.store, TestRules)
	ctx, holder := s.T().Context(), s.Holder(1)
	_, err := wallet.Expand(ctx, holder, KindShields, 1)
	s.Require().NoError(err)
	s.Equal(Held{ShieldStorageLevel: 1}, s.held(holder))
	_, err = wallet.Grant(ctx, holder, KindShields, 1)
	s.Require().NoError(err)
	for level := 1; level <= 2; level++ {
		_, err = wallet.Expand(ctx, holder, KindSpreadClicks, level)
		s.Require().NoError(err)
	}
	s.Require().NoError(wallet.Spend(ctx, holder, KindShields))
	s.Equal(Held{ShieldStorageLevel: 1, SpreadStorageLevel: 2}, s.held(holder))
	for _, kind := range []Kind{KindEncloseClicks, KindRefill, KindVirus, KindTrap, KindBomb, KindMine, KindRally} {
		before := s.held(holder)
		gain, err := wallet.Expand(ctx, holder, kind, 1)
		s.Require().NoError(err)
		s.Equal(1, gain.After.StorageLevel(kind))
		s.Equal(gain.After, s.held(holder))
		for _, other := range Kinds {
			if other != kind {
				s.Equal(before.StorageLevel(other), gain.After.StorageLevel(other))
			}
		}
	}
	s.Equal(Held{}, s.held(s.Holder(2)))
}

func (s *StoreContractSuite) TestARefusedChangeKeepsNothingAndSaysWhy() {
	s.keep(s.Holder(1), Held{Bombs: 1})
	refused := errors.New("refused")

	err := s.store.Change(s.T().Context(), s.Holder(1), func(Held) (Held, error) { return Held{}, refused })

	s.Require().ErrorIs(err, refused)
	s.Equal(Held{Bombs: 1}, s.held(s.Holder(1)))
}

func (s *StoreContractSuite) TestChangesToOneHolderNeverOverlap() {
	const changes = 20

	var wg sync.WaitGroup
	for range changes {
		wg.Go(func() {
			s.NoError(s.store.Change(s.T().Context(), s.Holder(1), func(held Held) (Held, error) {
				held.Shields++
				return held, nil
			}))
		})
	}
	wg.Wait()

	s.Equal(changes, s.held(s.Holder(1)).Shields, "each change saw the one before it, so two tabs never spend one charge")
}
