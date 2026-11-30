package deliver_time_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/deliver_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refuse_payment_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

var now = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)

// flags answers each payment as the flags module would: the same each time it is asked.
type flags struct {
	answer error
	asked  []payments.Received
}

func (f *flags) GrantTime(_ context.Context, received payments.Received) error {
	f.asked = append(f.asked, received)
	return f.answer
}

type fixture struct {
	store    *payments.MemoryStore
	outbox   *cpatomic.FakeOutbox
	received payments.Received
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	f := fixture{store: payments.NewMemoryStore(), outbox: &cpatomic.FakeOutbox{}}
	payment, told, err := payments.Pay(payments.Charged{
		ID: "in_1", Order: payments.TestOrder(orders.AccountID{15: 1}, plans.Month, now.Add(-time.Hour)),
		Intent: "pi_1", Subscription: "sub_1", PeriodEndsAt: now.AddDate(0, 1, 0), Amount: 1000, Currency: "eur",
		At: now.Add(-time.Hour),
	})
	require.NoError(t, err)
	require.NoError(t, f.store.Save(t.Context(), payment))
	f.received, err = payments.ReceivedOf(told)
	require.NoError(t, err)
	return f
}

func (f fixture) deliver(answer error) (*deliver_time_usecase.UseCase, *flags) {
	asked := &flags{answer: answer}
	return deliver_time_usecase.New(cptime.NewFixedClock(now), asked,
		refuse_payment_usecase.New(cpatomic.FakeTransactioner{}, f.store, f.outbox)), asked
}

func TestAPaymentsTimeIsAskedOfTheFlagsAndNothingKeptOnAnAnswer(t *testing.T) {
	f := newFixture(t)
	useCase, asked := f.deliver(nil)

	require.NoError(t, useCase.Execute(t.Context(), f.received))

	assert.Equal(t, []payments.Received{f.received}, asked.asked)
	assert.Equal(t, now.AddDate(0, 1, 0).Add(payments.RenewalGrace), asked.asked[0].LastsUntil)
	assert.Equal(t, payments.Paid, f.store.Kept()[0].State)
	assert.Empty(t, f.outbox.Recorded())
}

func TestARefusalForGoodKeepsThePaymentRefusedAndTellsIt(t *testing.T) {
	f := newFixture(t)
	useCase, _ := f.deliver(payments.Refusal{Why: "r-0000000001: the flag is held by another account"})

	require.NoError(t, useCase.Execute(t.Context(), f.received), "a refusal is an answer: the fact is acked")

	assert.Equal(t, payments.Refused, f.store.Kept()[0].State)
	require.Len(t, f.outbox.Recorded(), 1)
	refused, ok := f.outbox.Recorded()[0].(*shopv1.PaymentRefused)
	require.True(t, ok)
	assert.Equal(t, "in_1", refused.GetPaymentId())
	assert.Equal(t, "r-0000000001: the flag is held by another account", refused.GetWhy())
	assert.Equal(t, now, refused.GetRefusedAt().AsTime())
}

// The fact comes again after a crash between the commit and the ack: the flags module answers the same refusal, and the
// payment is refused already.
func TestAPaymentRefusedAndAskedAgainIsToldRefusedOnce(t *testing.T) {
	f := newFixture(t)
	useCase, _ := f.deliver(payments.Refusal{Why: "the flag was removed"})

	require.NoError(t, useCase.Execute(t.Context(), f.received))
	require.NoError(t, useCase.Execute(t.Context(), f.received))

	assert.Len(t, f.outbox.Recorded(), 1)
}

func TestNoAnswerIsAnErrorAndKeepsNothing(t *testing.T) {
	f := newFixture(t)
	down := errors.New("the flags module did not answer")
	useCase, _ := f.deliver(down)

	require.ErrorIs(t, useCase.Execute(t.Context(), f.received), down, "the fact stays pending")

	assert.Equal(t, payments.Paid, f.store.Kept()[0].State)
	assert.Empty(t, f.outbox.Recorded())
}
