package taken_back_subscriber_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/take_back_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/taken_back_subscriber"
)

var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

type flags struct {
	refusing payments.PaymentID
	down     bool
	asked    []payments.PaymentID
}

func (f *flags) TakeBack(_ context.Context, id payments.PaymentID) error {
	f.asked = append(f.asked, id)
	switch {
	case f.down:
		return errors.New("the flags module did not answer")
	case id == f.refusing:
		return fmt.Errorf("%w: not a grant", payments.ErrRefused)
	}
	return nil
}

func takenBack(id string) *shopv1.PaymentTakenBack {
	return &shopv1.PaymentTakenBack{PaymentId: id, TakenBackAt: timestamppb.New(now)}
}

func TestEachPaymentTakenBackAsksForItsTimeBackAndARefusalIsAcked(t *testing.T) {
	asked := &flags{refusing: "in_2"}
	subscriber := taken_back_subscriber.New(take_back_time_usecase.New(asked))

	for _, id := range []string{"cs_1", "in_2", "in_2", "cs_1"} {
		require.NoError(t, subscriber.Handle(t.Context(), takenBack(id)))
	}

	assert.Equal(t, []payments.PaymentID{"cs_1", "in_2", "in_2", "cs_1"}, asked.asked,
		"asked at each word: the flags module takes back once")
}

func TestNoAnswerIsAskedAgain(t *testing.T) {
	subscriber := taken_back_subscriber.New(take_back_time_usecase.New(&flags{down: true}))

	require.Error(t, subscriber.Handle(t.Context(), takenBack("cs_1")))
}

func TestAFactThatDoesNotReadAsksNothing(t *testing.T) {
	asked := &flags{}

	err := taken_back_subscriber.New(take_back_time_usecase.New(asked)).Handle(t.Context(), takenBack("pi_1"))

	require.ErrorIs(t, err, payments.ErrInvalidPayment)
	assert.Empty(t, asked.asked)
}
