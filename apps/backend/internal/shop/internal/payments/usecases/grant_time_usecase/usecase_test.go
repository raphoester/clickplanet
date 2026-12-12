package grant_time_usecase_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/grant_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

type flags struct {
	answer error
	asked  []payments.Taken
}

func (f *flags) Grant(_ context.Context, taken payments.Taken) error {
	f.asked = append(f.asked, taken)
	return f.answer
}

type fixture struct {
	store   *payments.MemoryStore
	outbox  *cpatomic.FakeOutbox
	flags   *flags
	useCase *grant_time_usecase.UseCase
	taken   payments.Taken
}

func newFixture(t *testing.T, answer error) fixture {
	t.Helper()
	f := fixture{store: payments.NewMemoryStore(), outbox: &cpatomic.FakeOutbox{}, flags: &flags{answer: answer}}
	f.useCase = grant_time_usecase.New(cpatomic.FakeTransactioner{}, f.flags, f.store, f.outbox, cptime.NewFixedClock(now))
	f.taken = payments.Taken{
		ID: "cs_1", Order: payments.TestOrder(orders.AccountID{15: 1}, plans.Week, now.Add(-time.Hour)),
		At: now.Add(-time.Hour),
	}
	payment, _, err := payments.Pay(payments.Charged{
		ID: f.taken.ID, Order: f.taken.Order, Intent: "pi_1", Amount: 400, Currency: "eur", At: f.taken.At,
	})
	require.NoError(t, err)
	require.NoError(t, f.store.Save(t.Context(), payment))
	return f
}

func TestAPaymentsTimeGrantedLeavesItPaid(t *testing.T) {
	f := newFixture(t, nil)

	require.NoError(t, f.useCase.Execute(t.Context(), f.taken))

	assert.Equal(t, []payments.Taken{f.taken}, f.flags.asked)
	assert.Equal(t, payments.Paid, f.store.Kept()[0].State)
	assert.Equal(t, now, f.store.Granted(f.taken.ID))
	assert.Empty(t, f.outbox.Recorded())
}

func TestARefusalForGoodKeepsThePaymentRefusedAndTellsItOnce(t *testing.T) {
	f := newFixture(t, fmt.Errorf("%w: the flag was removed", payments.ErrRefused))

	require.ErrorIs(t, f.useCase.Execute(t.Context(), f.taken), payments.ErrRefused)
	require.ErrorIs(t, f.useCase.Execute(t.Context(), f.taken), payments.ErrRefused)

	assert.Equal(t, payments.Refused, f.store.Kept()[0].State)
	assert.Equal(t, now, f.store.Kept()[0].DecidedAt)
	require.Len(t, f.outbox.Recorded(), 1, "told twice, refunded once")
	assert.True(t, proto.Equal(&shopv1.PaymentRefused{PaymentId: "cs_1", RefusedAt: timestamppb.New(now)},
		f.outbox.Recorded()[0]), "%v", f.outbox.Recorded()[0])
}

func TestARefusalOfAPaymentTakenBackAlreadyTellsNothing(t *testing.T) {
	f := newFixture(t, fmt.Errorf("%w: the flag was removed", payments.ErrRefused))
	payment, err := f.store.Payment(t.Context(), "cs_1")
	require.NoError(t, err)
	taken, _, _ := payment.TakenBack(now.Add(-time.Minute))
	require.NoError(t, f.store.Save(t.Context(), taken))

	require.ErrorIs(t, f.useCase.Execute(t.Context(), f.taken), payments.ErrRefused)

	assert.Equal(t, payments.TakenBack, f.store.Kept()[0].State)
	assert.Empty(t, f.outbox.Recorded())
}

func TestNoAnswerKeepsNothingAndIsAskedAgain(t *testing.T) {
	f := newFixture(t, errors.New("the flags module did not answer"))

	err := f.useCase.Execute(t.Context(), f.taken)

	require.Error(t, err)
	assert.NotErrorIs(t, err, payments.ErrRefused)
	assert.Equal(t, payments.Paid, f.store.Kept()[0].State)
	assert.Empty(t, f.outbox.Recorded())
}
