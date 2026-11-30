//go:build testing

package payments

import (
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

// StoreContractSuite is what every Store keeps.
type StoreContractSuite struct {
	suite.Suite
	NewStore func() Store

	store Store
}

var (
	paidAt = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	buyer  = orders.AccountID{15: 1}
)

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

func (s *StoreContractSuite) paid(id PaymentID, intent IntentID) Payment {
	payment, _, err := Pay(Charged{
		ID: id, Order: TestOrder(buyer, plans.Week, paidAt.Add(-time.Minute)), Intent: intent, Amount: 400,
		Currency: "eur", At: paidAt,
	})
	s.Require().NoError(err)
	s.Require().NoError(s.store.Save(s.T().Context(), payment))
	return payment
}

func (s *StoreContractSuite) TestAPaymentIsReadAsItWasKept() {
	payment := s.paid("cs_1", "pi_1")

	kept, err := s.store.Payment(s.T().Context(), "cs_1")
	s.Require().NoError(err)
	s.Equal(payment.TakeSnapshot(), kept.TakeSnapshot())
}

func (s *StoreContractSuite) TestAPaymentIsFoundByItsIntent() {
	payment := s.paid("in_1", "pi_1")
	s.paid("cs_2", "pi_2")

	kept, err := s.store.OfIntent(s.T().Context(), "pi_1")
	s.Require().NoError(err)
	s.Equal(payment.TakeSnapshot(), kept.TakeSnapshot())
}

func (s *StoreContractSuite) TestAPaymentNeverKeptIsUnknown() {
	_, err := s.store.Payment(s.T().Context(), "cs_1")
	s.Require().ErrorIs(err, ErrUnknownPayment)
	_, err = s.store.OfIntent(s.T().Context(), "pi_1")
	s.Require().ErrorIs(err, ErrUnknownPayment)
}

func (s *StoreContractSuite) TestAPaymentTakenBackKeepsItsState() {
	payment := s.paid("cs_1", "pi_1")
	taken, _, _ := payment.TakenBack(paidAt.Add(time.Hour))
	s.Require().NoError(s.store.Save(s.T().Context(), taken))

	kept, err := s.store.Payment(s.T().Context(), "cs_1")
	s.Require().NoError(err)
	s.Equal(taken.TakeSnapshot(), kept.TakeSnapshot())
}

func (s *StoreContractSuite) TestAFlagsPaymentKeepsItsFlag() {
	target, err := orders.ParseTarget("", "r-0000000001")
	s.Require().NoError(err)
	payment, _, err := Pay(Charged{
		ID: "in_1", Order: orders.Snapshot{Buyer: buyer, Plan: plans.Year, Target: target, AgreedAt: paidAt},
		Intent: "pi_1", Amount: 6000, Currency: "eur", At: paidAt,
	})
	s.Require().NoError(err)
	s.Require().NoError(s.store.Save(s.T().Context(), payment))

	kept, err := s.store.Payment(s.T().Context(), "in_1")
	s.Require().NoError(err)
	s.Equal(payment.TakeSnapshot(), kept.TakeSnapshot())
}

func (s *StoreContractSuite) TestThePaymentsForATargetAreFoundTheFirstPaidFirst() {
	later := s.paid("in_2", "pi_2")
	first, _, err := Pay(Charged{
		ID: "cs_1", Order: TestOrder(buyer, plans.Week, paidAt.Add(-2*time.Hour)), Intent: "pi_1", Amount: 400,
		Currency: "eur", At: paidAt.Add(-time.Hour),
	})
	s.Require().NoError(err)
	s.Require().NoError(s.store.Save(s.T().Context(), first))
	other, err := orders.ParseTarget("", "r-0000000001")
	s.Require().NoError(err)
	elsewhere, _, err := Pay(Charged{
		ID: "cs_3", Order: orders.Snapshot{Buyer: buyer, Plan: plans.Week, Target: other, AgreedAt: paidAt},
		Intent: "pi_3", Amount: 400, Currency: "eur", At: paidAt,
	})
	s.Require().NoError(err)
	s.Require().NoError(s.store.Save(s.T().Context(), elsewhere))

	kept, err := s.store.OfTarget(s.T().Context(), first.TakeSnapshot().Order.Target)
	s.Require().NoError(err)
	s.Require().Len(kept, 2)
	s.Equal(first.TakeSnapshot(), kept[0].TakeSnapshot())
	s.Equal(later.TakeSnapshot(), kept[1].TakeSnapshot())
}

func (s *StoreContractSuite) TestAnInvoiceKeepsItsSubscription() {
	payment, _, err := Pay(Charged{
		ID: "in_1", Order: TestOrder(buyer, plans.Month, paidAt), Intent: "pi_1", Subscription: "sub_1",
		PeriodEndsAt: paidAt.AddDate(0, 1, 0), Amount: 1000, Currency: "eur", At: paidAt,
	})
	s.Require().NoError(err)
	s.Require().NoError(s.store.Save(s.T().Context(), payment))

	kept, err := s.store.Payment(s.T().Context(), "in_1")
	s.Require().NoError(err)
	s.Equal(payment.TakeSnapshot(), kept.TakeSnapshot())
	subscription, ok := kept.Subscription()
	s.True(ok)
	s.Equal(renewals.SubscriptionID("sub_1"), subscription)
}

func (s *StoreContractSuite) TestAPaymentRefusedKeepsItsStateAndStaysRefundable() {
	payment := s.paid("cs_1", "pi_1")
	refused, _, changed := payment.Refused("the flag was removed", paidAt.Add(time.Hour))
	s.Require().True(changed)
	s.Require().NoError(s.store.Save(s.T().Context(), refused))

	kept, err := s.store.Payment(s.T().Context(), "cs_1")
	s.Require().NoError(err)
	s.Equal(refused.TakeSnapshot(), kept.TakeSnapshot())
	intent, refundable := kept.Refundable()
	s.True(refundable)
	s.Equal(IntentID("pi_1"), intent)
}

func (s *StoreContractSuite) TestATakeBackHeardBeforeItsPaymentIsKeptByItsIntent() {
	_, found, err := s.store.EarlyTakeBack(s.T().Context(), "pi_1")
	s.Require().NoError(err)
	s.False(found)

	s.Require().NoError(s.store.KeepEarlyTakeBack(s.T().Context(), EarlyTakeBack{Intent: "pi_1", At: paidAt}))
	s.Require().NoError(s.store.KeepEarlyTakeBack(s.T().Context(),
		EarlyTakeBack{Intent: "pi_1", At: paidAt.Add(time.Hour)}), "a dispute after the refund")

	early, found, err := s.store.EarlyTakeBack(s.T().Context(), "pi_1")
	s.Require().NoError(err)
	s.True(found)
	s.Equal(EarlyTakeBack{Intent: "pi_1", At: paidAt}, early, "the first kept")
}

func (s *StoreContractSuite) TestTheEarlyTakeBacksBeforeATimeAreForgotten() {
	s.Require().NoError(s.store.KeepEarlyTakeBack(s.T().Context(), EarlyTakeBack{Intent: "pi_old", At: paidAt}))
	s.Require().NoError(s.store.KeepEarlyTakeBack(s.T().Context(),
		EarlyTakeBack{Intent: "pi_new", At: paidAt.Add(time.Hour)}))

	s.Require().NoError(s.store.ForgetEarlyTakeBacks(s.T().Context(), paidAt.Add(time.Minute)))

	_, found, err := s.store.EarlyTakeBack(s.T().Context(), "pi_old")
	s.Require().NoError(err)
	s.False(found)
	_, found, err = s.store.EarlyTakeBack(s.T().Context(), "pi_new")
	s.Require().NoError(err)
	s.True(found)
}
