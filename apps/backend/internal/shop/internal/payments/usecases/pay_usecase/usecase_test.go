package pay_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/pay_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

var now = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)

type intents map[payments.PaymentID]payments.IntentID

func (i intents) IntentOf(_ context.Context, invoice payments.PaymentID) (payments.IntentID, error) {
	return i[invoice], nil
}

type fixture struct {
	store   *payments.MemoryStore
	outbox  *cpatomic.FakeOutbox
	useCase *pay_usecase.UseCase
}

func newFixture() fixture {
	f := fixture{store: payments.NewMemoryStore(), outbox: &cpatomic.FakeOutbox{}}
	f.useCase = pay_usecase.New(cpatomic.FakeTransactioner{}, notices.NewMemoryInbox(), f.store,
		intents{"in_1": "pi_9"}, f.outbox)
	return f
}

func charged(id payments.PaymentID, plan plans.Plan, intent payments.IntentID) payments.Charged {
	return payments.Charged{
		ID: id, Order: payments.TestOrder(orders.AccountID{15: 1}, plan, now.Add(-time.Minute)), Intent: intent,
		Amount: 400, Currency: "eur", At: now,
	}
}

func TestAPaymentIsKeptAndTold(t *testing.T) {
	f := newFixture()

	require.NoError(t, f.useCase.Execute(t.Context(), pay_usecase.In{
		Event: "evt_1", Charged: charged("cs_1", plans.Week, "pi_1"),
	}))

	require.Len(t, f.store.Kept(), 1)
	assert.Equal(t, payments.Paid, f.store.Kept()[0].State)
	require.Len(t, f.outbox.Recorded(), 1)
	assert.True(t, proto.Equal(&shopv1.PaymentReceived{
		PaymentId: "cs_1", Plan: shopv1.Plan_PLAN_WEEK, PaidAt: timestamppb.New(now),
		Target:    &shopv1.PaymentReceived_SubmissionId{SubmissionId: "00000000-0000-0000-0000-000000000001"},
		AccountId: orders.AccountID{15: 1}.String(), OrderedAt: timestamppb.New(now.Add(-time.Minute)),
	}, f.outbox.Recorded()[0]), "a week lasts its week: %v", f.outbox.Recorded()[0])
}

func TestAnInvoiceIsKeptWithItsIntentAndSubscriptionAndLastsItsPeriodAndADay(t *testing.T) {
	f := newFixture()
	invoice := charged("in_1", plans.Month, "")
	invoice.Subscription, invoice.PeriodEndsAt = "sub_1", now.AddDate(0, 1, 0)

	require.NoError(t, f.useCase.Execute(t.Context(), pay_usecase.In{Event: "evt_1", Charged: invoice, Invoice: true}))

	assert.Equal(t, payments.IntentID("pi_9"), f.store.Kept()[0].Intent, "read from Stripe")
	assert.Equal(t, renewals.SubscriptionID("sub_1"), f.store.Kept()[0].Subscription)
	received, ok := f.outbox.Recorded()[0].(*shopv1.PaymentReceived)
	require.True(t, ok)
	assert.Equal(t, shopv1.Plan_PLAN_MONTH, received.GetPlan())
	assert.Equal(t, now.AddDate(0, 1, 0).Add(payments.RenewalGrace), received.GetLastsUntil().AsTime())
	assert.Equal(t, 24*time.Hour, payments.RenewalGrace, "a day of grace (the owner, 2026-11-30)")
}

func TestAPaymentWhoseRefundCameFirstIsKeptTakenBackAndToldToNobody(t *testing.T) {
	f := newFixture()
	require.NoError(t, f.store.KeepEarlyTakeBack(t.Context(),
		payments.EarlyTakeBack{Intent: "pi_1", At: now.Add(-time.Minute)}))

	require.NoError(t, f.useCase.Execute(t.Context(), pay_usecase.In{
		Event: "evt_1", Charged: charged("cs_1", plans.Week, "pi_1"),
	}))

	require.Len(t, f.store.Kept(), 1)
	assert.Equal(t, payments.TakenBack, f.store.Kept()[0].State)
	assert.Equal(t, now.Add(-time.Minute), f.store.Kept()[0].DecidedAt)
	assert.Empty(t, f.outbox.Recorded(), "it buys nothing: the flags module never hears of it")
}

func TestAnEventToldAgainPaysOnce(t *testing.T) {
	f := newFixture()
	in := pay_usecase.In{Event: "evt_1", Charged: charged("cs_1", plans.Week, "pi_1")}

	require.NoError(t, f.useCase.Execute(t.Context(), in))
	require.NoError(t, f.useCase.Execute(t.Context(), in))

	assert.Len(t, f.outbox.Recorded(), 1)
}

func TestAPaymentToldByTwoEventsPaysOnce(t *testing.T) {
	f := newFixture()

	require.NoError(t, f.useCase.Execute(t.Context(), pay_usecase.In{
		Event: "evt_1", Charged: charged("cs_1", plans.Week, "pi_1"),
	}))
	require.NoError(t, f.useCase.Execute(t.Context(), pay_usecase.In{
		Event: "evt_2", Charged: charged("cs_1", plans.Week, "pi_1"),
	}))

	assert.Len(t, f.outbox.Recorded(), 1)
}
