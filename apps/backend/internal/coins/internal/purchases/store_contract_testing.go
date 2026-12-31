//go:build testing

package purchases

import (
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

type StoreContractSuite struct {
	suite.Suite

	NewStore func() Store
}

var (
	contractAccount = wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	contractAt      = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
)

func (s *StoreContractSuite) TestAPurchaseNeverSavedIsNone() {
	_, err := s.NewStore().Purchase(s.T().Context(), ID{15: 1})

	s.Require().ErrorIs(err, ErrNoPurchase)
}

func (s *StoreContractSuite) TestStorageKeepsTheHighestDeliveredLevelAndReservesPendingUpgrades() {
	store := s.NewStore()
	ctx := s.T().Context()
	p := Snapshot{
		ID: ID{15: 1}, Account: contractAccount, BoughtAt: contractAt,
		Offer: offers.Offer{Item: offers.ShieldCapacity, Quantity: 1, Price: 150},
	}
	check := func(account wallets.AccountID, item offers.Item, want Storage) {
		got, err := store.Storage(ctx, account, item)
		s.Require().NoError(err)
		s.Equal(want, got)
	}
	s.Require().NoError(store.Save(ctx, p.Restore()))
	check(contractAccount, offers.ShieldCapacity, Storage{Pending: true})
	check(contractAccount, offers.SpreadCapacity, Storage{})
	check(wallets.AccountID{15: 9}, offers.ShieldCapacity, Storage{})
	p.Delivered, p.Kept = true, p.Offer.Quantity
	s.Require().NoError(store.Save(ctx, p.Restore()))
	check(contractAccount, offers.ShieldCapacity, Storage{Level: 1})

	p = Snapshot{
		ID: ID{15: 2}, Account: contractAccount, BoughtAt: contractAt,
		Offer: offers.Offer{Item: offers.ShieldCapacity, Quantity: 2, Price: 300},
	}
	s.Require().NoError(store.Save(ctx, p.Restore()))
	check(contractAccount, offers.ShieldCapacity, Storage{Level: 1, Pending: true})
	p.Delivered, p.Refunded = true, p.Offer.Price
	s.Require().NoError(store.Save(ctx, p.Restore()))
	check(contractAccount, offers.ShieldCapacity, Storage{Level: 1})
	p.ID, p.Kept, p.Refunded = ID{15: 3}, p.Offer.Quantity, 0
	s.Require().NoError(store.Save(ctx, p.Restore()))
	check(contractAccount, offers.ShieldCapacity, Storage{Level: 2})
}

func (s *StoreContractSuite) TestAPurchaseOfEachItemIsReadBackPaidThenDelivered() {
	store := s.NewStore()
	items := []offers.Item{
		offers.StreakFreeze, offers.ShieldCapacity, offers.SpreadCapacity, offers.EncloseCapacity,
		offers.RefillCapacity, offers.VirusCapacity, offers.TrapCapacity, offers.BombCapacity, offers.MineCapacity,
		offers.RallyCapacity,
	}
	for number := range planetv1.BonusKind_name {
		if charge, known := offers.ChargeOf(planetv1.BonusKind(number)); known {
			items = append(items, charge)
		}
	}
	for i, item := range items {
		paid := Snapshot{
			ID: ID{0: byte(i + 1)}, Account: contractAccount, Offer: offers.Offer{Item: item, Quantity: 3, Price: 90},
			BoughtAt: contractAt,
		}
		s.Require().NoError(store.Save(s.T().Context(), paid.Restore()), "%s", item)
		delivered := paid
		delivered.Delivered, delivered.Kept = true, paid.Offer.Quantity
		if !item.Capacity() {
			delivered.Kept, delivered.Refunded = 1, 60
		}
		s.Require().NoError(store.Save(s.T().Context(), delivered.Restore()))

		kept, err := store.Purchase(s.T().Context(), paid.ID)
		s.Require().NoError(err)
		s.Equal(delivered, kept.TakeSnapshot())
	}
}

func (s *StoreContractSuite) TestAForgottenAccountsPurchasesAreGone() {
	store := s.NewStore()
	other := Snapshot{ID: ID{15: 2}, Account: wallets.AccountID{15: 9}, Offer: offers.Offer{Item: "bomb", Quantity: 1, Price: 50}, BoughtAt: contractAt}
	s.Require().NoError(store.Save(s.T().Context(), Snapshot{ID: ID{15: 1}, Account: contractAccount, Offer: other.Offer, BoughtAt: contractAt}.Restore()))
	s.Require().NoError(store.Save(s.T().Context(), other.Restore()))

	s.Require().NoError(store.Forget(s.T().Context(), contractAccount))

	_, err := store.Purchase(s.T().Context(), ID{15: 1})
	s.Require().ErrorIs(err, ErrNoPurchase)
	_, err = store.Purchase(s.T().Context(), other.ID)
	s.Require().NoError(err)
}
