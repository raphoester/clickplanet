package received_subscriber_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/received_subscriber"
)

type useCase struct {
	asked []payments.Received
}

func (u *useCase) Execute(_ context.Context, received payments.Received) error {
	u.asked = append(u.asked, received)
	return nil
}

func TestEachPaymentToldIsAskedOfTheFlagsEachTimeItIsHeard(t *testing.T) {
	paidAt := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	asked := &useCase{}
	event := &shopv1.PaymentReceived{
		PaymentId: "in_1", Target: &shopv1.PaymentReceived_Flag{Flag: "r-0000000001"}, Plan: shopv1.Plan_PLAN_YEAR,
		AccountId: orders.AccountID{15: 1}.String(), OrderedAt: timestamppb.New(paidAt.Add(-time.Minute)),
		PaidAt: timestamppb.New(paidAt), LastsUntil: timestamppb.New(paidAt.AddDate(1, 0, 1)),
	}

	require.NoError(t, received_subscriber.New(asked).Handle(t.Context(), event))
	require.NoError(t, received_subscriber.New(asked).Handle(t.Context(), event), "heard again, asked again")

	target, err := orders.ParseTarget("", "r-0000000001")
	require.NoError(t, err)
	want := payments.Received{
		ID: "in_1", At: paidAt, LastsUntil: paidAt.AddDate(1, 0, 1),
		Order: orders.Snapshot{
			Buyer: orders.AccountID{15: 1}, Plan: plans.Year, Target: target, AgreedAt: paidAt.Add(-time.Minute),
		},
	}
	assert.Equal(t, []payments.Received{want, want}, asked.asked, "the flags module answers the second the same")
}

func TestAPaymentToldWithoutWhatItBoughtIsAnError(t *testing.T) {
	asked := &useCase{}

	err := received_subscriber.New(asked).Handle(t.Context(), &shopv1.PaymentReceived{PaymentId: "in_1"})

	require.Error(t, err)
	assert.Empty(t, asked.asked)
}
