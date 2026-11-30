package refuse_payment_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refuse_payment_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

var now = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)

func paid(t *testing.T) (*payments.MemoryStore, *cpatomic.FakeOutbox, *refuse_payment_usecase.UseCase) {
	t.Helper()
	store, outbox := payments.NewMemoryStore(), &cpatomic.FakeOutbox{}
	payment, _, err := payments.Pay(payments.Charged{
		ID: "in_1", Order: payments.TestOrder(orders.AccountID{15: 1}, plans.Month, now.Add(-time.Hour)),
		Intent: "pi_1", Amount: 1000, Currency: "eur", At: now.Add(-time.Hour),
	})
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), payment))
	return store, outbox, refuse_payment_usecase.New(cpatomic.FakeTransactioner{}, store, outbox)
}

func TestAPaymentRefusedIsKeptRefusedAndTold(t *testing.T) {
	store, outbox, useCase := paid(t)

	require.NoError(t, useCase.Execute(t.Context(), refuse_payment_usecase.In{
		Payment: "in_1", Why: "the flag is held by another account", At: now,
	}))

	assert.Equal(t, payments.Refused, store.Kept()[0].State)
	require.Len(t, outbox.Recorded(), 1)
	assert.True(t, proto.Equal(&shopv1.PaymentRefused{
		PaymentId: "in_1", Why: "the flag is held by another account", RefusedAt: timestamppb.New(now),
	}, outbox.Recorded()[0]), "%v", outbox.Recorded()[0])
}

// The call's answer and the flags' TimeRefused both tell one refusal, in either order, and a crash before the ack tells
// it again.
func TestAPaymentRefusedTwiceIsToldOnce(t *testing.T) {
	store, outbox, useCase := paid(t)
	in := refuse_payment_usecase.In{Payment: "in_1", Why: "the flag was removed", At: now}

	require.NoError(t, useCase.Execute(t.Context(), in))
	require.NoError(t, useCase.Execute(t.Context(), in))

	assert.Equal(t, payments.Refused, store.Kept()[0].State)
	assert.Len(t, outbox.Recorded(), 1)
}

func TestAPaymentTakenBackBeforeItsRefusalStaysTakenBack(t *testing.T) {
	store, outbox, useCase := paid(t)
	payment, err := store.Payment(t.Context(), "in_1")
	require.NoError(t, err)
	taken, _, _ := payment.TakenBack(now.Add(-time.Minute))
	require.NoError(t, store.Save(t.Context(), taken))

	require.NoError(t, useCase.Execute(t.Context(), refuse_payment_usecase.In{Payment: "in_1", Why: "x", At: now}))

	assert.Equal(t, payments.TakenBack, store.Kept()[0].State, "its money went back already")
	assert.Empty(t, outbox.Recorded())
}

func TestAPaymentTheShopNeverKeptIsAnError(t *testing.T) {
	_, outbox, useCase := paid(t)

	err := useCase.Execute(t.Context(), refuse_payment_usecase.In{Payment: "in_9", Why: "x", At: now})

	require.ErrorIs(t, err, payments.ErrUnknownPayment)
	assert.Empty(t, outbox.Recorded())
}
