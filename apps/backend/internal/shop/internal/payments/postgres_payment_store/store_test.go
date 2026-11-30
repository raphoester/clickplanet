package postgres_payment_store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "shop", migrations.FS)
	suite.Run(t, &payments.StoreContractSuite{
		NewStore: func() payments.Store {
			require.NoError(t, db.Purge(t.Context()))
			return postgres_payment_store.New(db)
		},
	})
}

// A payment and its refund told at once: the payment's transaction reads the early take-backs of its intent, the
// refund's the payment of it. Each waits on the intent, so the second sees what the first kept, whichever is first.
func TestAPaymentAndItsRefundToldAtOnceWaitOnTheIntent(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "shop", migrations.FS)
	store := postgres_payment_store.New(db)
	at := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	payment, _, err := payments.Pay(payments.Charged{
		ID: "cs_1", Order: payments.TestOrder(orders.AccountID{15: 1}, plans.Week, at), Intent: "pi_1", Amount: 400,
		Currency: "eur", At: at,
	})
	require.NoError(t, err)

	paying, paid := make(chan struct{}), make(chan error, 1)
	go func() {
		paid <- db.InTx(t.Context(), func(ctx context.Context) error {
			if _, _, err := store.EarlyTakeBack(ctx, "pi_1"); err != nil {
				return err //nolint:wrapcheck // the test reads it.
			}
			close(paying)
			time.Sleep(200 * time.Millisecond)
			return store.Save(ctx, payment)
		})
	}()
	<-paying
	var found payments.Payment
	require.NoError(t, db.InTx(t.Context(), func(ctx context.Context) error {
		var err error
		found, err = store.OfIntent(ctx, "pi_1")
		return err //nolint:wrapcheck // the test reads it.
	}), "the refund waited for the payment's transaction, and found the payment")
	require.NoError(t, <-paid)
	assert.Equal(t, payments.PaymentID("cs_1"), found.TakeSnapshot().ID)
}
