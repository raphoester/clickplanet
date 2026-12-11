package taken_subscriber_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/taken_subscriber"
)

var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

type flags struct {
	refusing payments.PaymentID
	down     bool
	asked    []payments.Taken
}

func (f *flags) Grant(_ context.Context, taken payments.Taken) error {
	f.asked = append(f.asked, taken)
	switch {
	case f.down:
		return errors.New("the flags module did not answer")
	case taken.ID == f.refusing:
		return fmt.Errorf("%w: the flag was removed", payments.ErrRefused)
	}
	return nil
}

type fixture struct {
	store      *payments.MemoryStore
	outbox     *cpatomic.FakeOutbox
	flags      *flags
	subscriber taken_subscriber.Subscriber
}

func newFixture(flags *flags) fixture {
	f := fixture{store: payments.NewMemoryStore(), outbox: &cpatomic.FakeOutbox{}, flags: flags}
	f.subscriber = taken_subscriber.New(
		grant_time_usecase.New(cpatomic.FakeTransactioner{}, flags, f.store, f.outbox, cptime.NewFixedClock(now)))
	return f
}

func (f fixture) paid(t *testing.T, id payments.PaymentID, plan plans.Plan) (payments.Taken, *shopv1.PaymentTaken) {
	t.Helper()
	charged := payments.Charged{
		ID: id, Order: payments.TestOrder(orders.AccountID{15: 1}, plan, now.Add(-time.Hour)),
		Intent: payments.IntentID("pi_" + id), Amount: 400, Currency: "eur", At: now.Add(-time.Minute),
	}
	payment, told, err := payments.Pay(charged)
	require.NoError(t, err)
	require.NoError(t, f.store.Save(t.Context(), payment))
	return payments.Taken{ID: id, Order: charged.Order, At: charged.At}, told
}

func TestEachPaymentToldIsAskedForItsTimeAndARefusalIsToldOnce(t *testing.T) {
	f := newFixture(&flags{refusing: "cs_refused"})
	refused, refusedFact := f.paid(t, "cs_refused", plans.Week)
	granted, grantedFact := f.paid(t, "in_granted", plans.Year)

	for _, fact := range []*shopv1.PaymentTaken{refusedFact, grantedFact, grantedFact, refusedFact} {
		require.NoError(t, f.subscriber.Handle(t.Context(), fact))
	}

	assert.Equal(t, []payments.Taken{refused, granted, granted, refused}, f.flags.asked)
	require.Len(t, f.outbox.Recorded(), 1)
	assert.True(t, proto.Equal(&shopv1.PaymentRefused{PaymentId: "cs_refused", RefusedAt: timestamppb.New(now)},
		f.outbox.Recorded()[0]), "%v", f.outbox.Recorded()[0])
}

func TestNoAnswerIsAskedAgain(t *testing.T) {
	f := newFixture(&flags{down: true})
	_, fact := f.paid(t, "cs_1", plans.Week)

	require.Error(t, f.subscriber.Handle(t.Context(), fact))
	assert.Empty(t, f.outbox.Recorded())
}

func TestAFactThatDoesNotReadAsksNothing(t *testing.T) {
	f := newFixture(&flags{})
	_, fact := f.paid(t, "cs_1", plans.Week)
	fact.Plan = shopv1.Plan_PLAN_UNSPECIFIED

	require.ErrorIs(t, f.subscriber.Handle(t.Context(), fact), plans.ErrInvalidPlan)
	require.ErrorIs(t, f.subscriber.Handle(t.Context(), &shopv1.PaymentTaken{PaymentId: "pi_1"}),
		payments.ErrInvalidPayment)
	assert.Empty(t, f.flags.asked)
}
