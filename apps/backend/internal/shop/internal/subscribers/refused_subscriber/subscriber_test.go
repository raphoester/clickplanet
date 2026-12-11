package refused_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refund_refused_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/refused_subscriber"
)

var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

type stripe struct {
	refunded []payments.IntentID
}

func (s *stripe) Refund(_ context.Context, intent payments.IntentID) error {
	s.refunded = append(s.refunded, intent)
	return nil
}

func (s *stripe) Cancel(context.Context, renewals.SubscriptionID) error {
	return nil
}

func refused(t *testing.T, store *payments.MemoryStore, id payments.PaymentID, intent payments.IntentID) {
	t.Helper()
	payment, _, err := payments.Pay(payments.Charged{
		ID: id, Order: payments.TestOrder(orders.AccountID{15: 1}, plans.Week, now.Add(-time.Hour)), Intent: intent,
		Amount: 400, Currency: "eur", At: now.Add(-time.Hour),
	})
	require.NoError(t, err)
	payment, _, _ = payment.Refused(now.Add(-time.Minute))
	require.NoError(t, store.Save(t.Context(), payment))
}

func told(id string) *shopv1.PaymentRefused {
	return &shopv1.PaymentRefused{PaymentId: id, RefusedAt: timestamppb.New(now)}
}

func TestEachPaymentRefusedIsRefunded(t *testing.T) {
	store, gate := payments.NewMemoryStore(), &stripe{}
	refused(t, store, "cs_1", "pi_1")
	refused(t, store, "in_2", "pi_2")
	subscriber := refused_subscriber.New(refund_refused_usecase.New(store, renewals.NewMemoryStore(), gate))

	for _, fact := range []*shopv1.PaymentRefused{told("cs_1"), told("in_2"), told("in_2"), told("cs_1")} {
		require.NoError(t, subscriber.Handle(t.Context(), fact))
	}

	assert.Equal(t, []payments.IntentID{"pi_1", "pi_2", "pi_2", "pi_1"}, gate.refunded,
		"Stripe refunds an intent once: the gateway asks under one key")
}

func TestAFactThatDoesNotReadRefundsNothing(t *testing.T) {
	gate := &stripe{}
	subscriber := refused_subscriber.New(
		refund_refused_usecase.New(payments.NewMemoryStore(), renewals.NewMemoryStore(), gate))

	require.ErrorIs(t, subscriber.Handle(t.Context(), told("stripe:cs_1")), payments.ErrInvalidPayment)
	assert.Empty(t, gate.refunded)
}
