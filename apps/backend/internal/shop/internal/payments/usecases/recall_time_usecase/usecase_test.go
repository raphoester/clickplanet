package recall_time_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/recall_time_usecase"
)

type asked struct {
	payment payments.PaymentID
	at      time.Time
}

type flags struct {
	answer error
	asked  []asked
}

func (f *flags) TakeBackTime(_ context.Context, payment payments.PaymentID, at time.Time) error {
	f.asked = append(f.asked, asked{payment: payment, at: at})
	return f.answer
}

func TestAPaymentTakenBackIsAskedOfTheFlagsByItsPaymentAndWhenItWasDecided(t *testing.T) {
	at := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	gate := &flags{}

	require.NoError(t, recall_time_usecase.New(gate).Execute(t.Context(), recall_time_usecase.In{Payment: "in_1", At: at}))

	assert.Equal(t, []asked{{payment: "in_1", at: at}}, gate.asked)
}

func TestNoAnswerIsAnError(t *testing.T) {
	down := errors.New("the flags module did not answer")

	err := recall_time_usecase.New(&flags{answer: down}).Execute(t.Context(), recall_time_usecase.In{Payment: "in_1"})

	require.ErrorIs(t, err, down, "the fact stays pending")
}
