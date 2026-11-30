package time_refused_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refuse_payment_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/time_refused_subscriber"
)

var refusedAt = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)

type useCase struct {
	asked []refuse_payment_usecase.In
}

func (u *useCase) Execute(_ context.Context, in refuse_payment_usecase.In) error {
	u.asked = append(u.asked, in)
	return nil
}

func TestAPaymentTheFlagsToldRefusedIsRefusedByItsGrant(t *testing.T) {
	asked := &useCase{}

	require.NoError(t, time_refused_subscriber.New(asked).Handle(t.Context(), &flagsv1.TimeRefused{
		GrantId: "stripe:in_1", RefusedAt: timestamppb.New(refusedAt), Why: "the name is taken",
	}))

	assert.Equal(t, []refuse_payment_usecase.In{{Payment: "in_1", Why: "the name is taken", At: refusedAt}}, asked.asked)
}

func TestARefusalToldWithNoWhyIsStillARefusal(t *testing.T) {
	asked := &useCase{}

	require.NoError(t, time_refused_subscriber.New(asked).Handle(t.Context(), &flagsv1.TimeRefused{
		GrantId: "stripe:in_1", RefusedAt: timestamppb.New(refusedAt),
	}))

	require.Len(t, asked.asked, 1)
	assert.NotEmpty(t, asked.asked[0].Why)
}

func TestAGrantTheShopNeverMadeIsAnError(t *testing.T) {
	asked := &useCase{}

	err := time_refused_subscriber.New(asked).Handle(t.Context(), &flagsv1.TimeRefused{GrantId: "operator:1"})

	require.ErrorIs(t, err, payments.ErrInvalidPayment)
	assert.Empty(t, asked.asked)
}
