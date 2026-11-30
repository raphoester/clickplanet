package take_back_usecase_test

import (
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
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/take_back_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

var now = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)

func paid(t *testing.T) (*payments.MemoryStore, *cpatomic.FakeOutbox, *take_back_usecase.UseCase) {
	t.Helper()
	store, outbox := payments.NewMemoryStore(), &cpatomic.FakeOutbox{}
	payment, _, err := payments.Pay(payments.Charged{
		ID: "cs_1", Order: payments.TestOrder(orders.AccountID{15: 1}, plans.Week, now.Add(-time.Hour)), Intent: "pi_1",
		Amount: 400, Currency: "eur", At: now.Add(-time.Hour),
	})
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), payment))
	return store, outbox, take_back_usecase.New(cpatomic.FakeTransactioner{}, notices.NewMemoryInbox(), store, outbox)
}

func TestARefundKeepsThePaymentTakenBackAndTellsIt(t *testing.T) {
	store, outbox, useCase := paid(t)

	require.NoError(t, useCase.Execute(t.Context(), take_back_usecase.In{Event: "evt_1", Intent: "pi_1", At: now}))

	assert.Equal(t, payments.TakenBack, store.Kept()[0].State)
	require.Len(t, outbox.Recorded(), 1)
	assert.True(t, proto.Equal(&shopv1.PaymentTakenBack{PaymentId: "cs_1", DecidedAt: timestamppb.New(now)},
		outbox.Recorded()[0]), "%v", outbox.Recorded()[0])
}

func TestARefundThenADisputeTakeThePaymentBackOnce(t *testing.T) {
	_, outbox, useCase := paid(t)

	require.NoError(t, useCase.Execute(t.Context(), take_back_usecase.In{Event: "evt_1", Intent: "pi_1", At: now}))
	require.NoError(t, useCase.Execute(t.Context(), take_back_usecase.In{Event: "evt_2", Intent: "pi_1", At: now}))

	assert.Len(t, outbox.Recorded(), 1)
}

func TestARefundOfAPaymentRefusedIsTold(t *testing.T) {
	store, outbox, useCase := paid(t)
	payment, err := store.Payment(t.Context(), "cs_1")
	require.NoError(t, err)
	refused, _, _ := payment.Refused("the flag was removed", now.Add(-time.Minute))
	require.NoError(t, store.Save(t.Context(), refused))

	require.NoError(t, useCase.Execute(t.Context(), take_back_usecase.In{Event: "evt_1", Intent: "pi_1", At: now}))

	assert.Equal(t, payments.TakenBack, store.Kept()[0].State, "its money went back")
	assert.Len(t, outbox.Recorded(), 1)
}

// A refund told before its payment, or of one of the account's other sales: kept by its intent, told to nobody.
func TestARefundOfAnIntentNoPaymentWasKeptForIsKeptEarly(t *testing.T) {
	store, outbox, useCase := paid(t)

	require.NoError(t, useCase.Execute(t.Context(), take_back_usecase.In{Event: "evt_1", Intent: "pi_2", At: now}))

	assert.Empty(t, outbox.Recorded())
	early, found, err := store.EarlyTakeBack(t.Context(), "pi_2")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, payments.EarlyTakeBack{Intent: "pi_2", At: now}, early)
	assert.Equal(t, payments.Paid, store.Kept()[0].State, "the payments kept are not touched")
}

func TestAnEarlyTakeBackIsForgottenOnceNoPaymentCanBeToldAnyMore(t *testing.T) {
	store, _, useCase := paid(t)
	require.NoError(t, useCase.Execute(t.Context(), take_back_usecase.In{
		Event: "evt_1", Intent: "pi_coaching", At: now.Add(-payments.EarlyKept - time.Minute),
	}))

	require.NoError(t, useCase.Execute(t.Context(), take_back_usecase.In{Event: "evt_2", Intent: "pi_2", At: now}))

	_, found, err := store.EarlyTakeBack(t.Context(), "pi_coaching")
	require.NoError(t, err)
	assert.False(t, found, "Stripe sends no event older than 30 days")
	_, found, err = store.EarlyTakeBack(t.Context(), "pi_2")
	require.NoError(t, err)
	assert.True(t, found)
}
