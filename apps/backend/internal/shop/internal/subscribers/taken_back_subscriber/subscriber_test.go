package taken_back_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/recall_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/taken_back_subscriber"
)

type useCase struct {
	asked []recall_time_usecase.In
}

func (u *useCase) Execute(_ context.Context, in recall_time_usecase.In) error {
	u.asked = append(u.asked, in)
	return nil
}

// Heard before the payment's own fact, or twice: the flags module takes it in any order, once.
func TestEachPaymentTakenBackIsAskedOfTheFlagsEachTimeItIsHeard(t *testing.T) {
	at := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	asked := &useCase{}
	event := &shopv1.PaymentTakenBack{PaymentId: "cs_1", DecidedAt: timestamppb.New(at)}

	require.NoError(t, taken_back_subscriber.New(asked).Handle(t.Context(), event))
	require.NoError(t, taken_back_subscriber.New(asked).Handle(t.Context(), event))

	in := recall_time_usecase.In{Payment: "cs_1", At: at}
	assert.Equal(t, []recall_time_usecase.In{in, in}, asked.asked)
}

func TestAPaymentTakenBackThatNamesNoPaymentIsAnError(t *testing.T) {
	asked := &useCase{}

	require.Error(t, taken_back_subscriber.New(asked).Handle(t.Context(), &shopv1.PaymentTakenBack{}))
	assert.Empty(t, asked.asked)
}
