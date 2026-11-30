package refund_refused_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refund_refused_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

var at = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)

type stripe struct {
	refunded  []payments.IntentID
	cancelled []renewals.SubscriptionID
}

func (s *stripe) Refund(_ context.Context, intent payments.IntentID) error {
	s.refunded = append(s.refunded, intent)
	return nil
}

func (s *stripe) Cancel(_ context.Context, id renewals.SubscriptionID) error {
	s.cancelled = append(s.cancelled, id)
	return nil
}

// kept is a payment refused, of a subscription's invoice when it names one, then taken back or not.
func kept(
	t *testing.T, id payments.PaymentID, subscription renewals.SubscriptionID, takenBack bool,
) *payments.MemoryStore {
	t.Helper()
	paid := payments.NewMemoryStore()
	payment, _, err := payments.Pay(payments.Charged{
		ID: id, Order: payments.TestOrder(orders.AccountID{15: 1}, plans.Month, at), Intent: "pi_1",
		Subscription: subscription, Amount: 1000, Currency: "eur", At: at,
	})
	require.NoError(t, err)
	payment, _, _ = payment.Refused("the flag was removed", at.Add(time.Minute))
	if takenBack {
		payment, _, _ = payment.TakenBack(at.Add(2 * time.Minute))
	}
	require.NoError(t, paid.Save(t.Context(), payment))
	return paid
}

func TestAPaymentRefusedIsRefundedInFull(t *testing.T) {
	gate := &stripe{}

	require.NoError(t, refund_refused_usecase.New(kept(t, "cs_1", "", false), renewals.NewMemoryStore(), gate).
		Execute(t.Context(), "cs_1"))

	assert.Equal(t, []payments.IntentID{"pi_1"}, gate.refunded)
	assert.Empty(t, gate.cancelled)
}

// The invoice's subscription is cancelled though its own event never came, or not yet: the order never buys time.
func TestTheSubscriptionARefusedInvoiceWasPaidForIsCancelledWithNoRenewalKept(t *testing.T) {
	gate := &stripe{}

	require.NoError(t, refund_refused_usecase.New(kept(t, "in_1", "sub_1", false), renewals.NewMemoryStore(), gate).
		Execute(t.Context(), "in_1"))

	assert.Equal(t, []renewals.SubscriptionID{"sub_1"}, gate.cancelled)
	assert.Equal(t, []payments.IntentID{"pi_1"}, gate.refunded)
}

// A late renewal of a flag another player claimed since: the order never buys time again.
func TestTheBuyersRenewalsOfARefusedPaymentAreCancelledOnce(t *testing.T) {
	gate := &stripe{}
	paid := kept(t, "in_1", "sub_1", false)
	renewed := renewals.NewMemoryStore()
	payment, err := paid.Payment(t.Context(), "in_1")
	require.NoError(t, err)
	target := payment.TakeSnapshot().Order.Target
	ours := renewals.TestRenewing("sub_1", orders.AccountID{15: 1}, at.AddDate(0, 1, 0), at)
	ours.Order.Target = target
	older := renewals.TestRenewing("sub_0", orders.AccountID{15: 1}, at.AddDate(0, 1, 0), at)
	older.Order.Target = target
	theirs := renewals.TestRenewing("sub_2", orders.AccountID{15: 2}, at.AddDate(0, 1, 0), at)
	theirs.Order.Target = target
	ended := renewals.TestRenewing("sub_3", orders.AccountID{15: 1}, at.AddDate(0, 1, 0), at)
	ended.Order.Target, ended.State = target, renewals.Ended
	renewed.Seed(ours, older, theirs, ended)

	require.NoError(t, refund_refused_usecase.New(paid, renewed, gate).Execute(t.Context(), "in_1"))

	assert.ElementsMatch(t, []renewals.SubscriptionID{"sub_1", "sub_0"}, gate.cancelled,
		"its own once, and the buyer's other ones while they may charge")
	assert.Equal(t, []payments.IntentID{"pi_1"}, gate.refunded)
}

func TestAPaymentRefusedThenTakenBackIsNotRefundedAgain(t *testing.T) {
	gate := &stripe{}

	require.NoError(t, refund_refused_usecase.New(kept(t, "in_1", "sub_1", true), renewals.NewMemoryStore(), gate).
		Execute(t.Context(), "in_1"))

	assert.Empty(t, gate.refunded)
	assert.Equal(t, []renewals.SubscriptionID{"sub_1"}, gate.cancelled, "it still renews no more")
}

func TestAPaymentTheShopNeverKeptIsAnError(t *testing.T) {
	gate := &stripe{}
	useCase := refund_refused_usecase.New(payments.NewMemoryStore(), renewals.NewMemoryStore(), gate)

	require.ErrorIs(t, useCase.Execute(t.Context(), "cs_9"), payments.ErrUnknownPayment)
	assert.Empty(t, gate.refunded)
}
