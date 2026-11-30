package payment_refused_subscriber_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/payment_refused_subscriber"
)

type useCase struct {
	asked []payments.PaymentID
}

func (u *useCase) Execute(_ context.Context, id payments.PaymentID) error {
	u.asked = append(u.asked, id)
	return nil
}

// Heard twice, Stripe answers the second refund and cancel as done already.
func TestEachPaymentRefusedIsRefundedByItsID(t *testing.T) {
	asked := &useCase{}
	event := &shopv1.PaymentRefused{PaymentId: "in_1", Why: "the flag was removed"}

	require.NoError(t, payment_refused_subscriber.New(asked).Handle(t.Context(), event))
	require.NoError(t, payment_refused_subscriber.New(asked).Handle(t.Context(), event))

	assert.Equal(t, []payments.PaymentID{"in_1", "in_1"}, asked.asked)
}

func TestAPaymentRefusedThatNamesNoPaymentIsAnError(t *testing.T) {
	asked := &useCase{}

	require.Error(t, payment_refused_subscriber.New(asked).Handle(t.Context(), &shopv1.PaymentRefused{}))
	assert.Empty(t, asked.asked)
}
