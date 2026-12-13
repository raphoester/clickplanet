package postgres_wallet_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

const beforeLocalPayments = 20261213070945

func TestLocalPaymentsStaysWithTheOriginalCheckoutAcrossRolloutChanges(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	var openings []wallet.TopUp
	f.gateway.onOpen = func(o wallet.TopUp) { openings = append(openings, o) }
	cardRequest := f.checkout(t, 50)
	f.gateway.openErr = errLost
	_, err := f.Create(ctx, cardRequest)
	require.ErrorIs(t, err, errLost)
	require.Len(t, openings, 1)
	require.False(t, openings[0].LocalPayments)

	enabled := f.restart().WithLocalPayments(true)
	f.gateway.openErr = nil
	card, err := enabled.Create(ctx, cardRequest)
	require.NoError(t, err)
	require.Len(t, openings, 2)
	require.Equal(t, openings[0], openings[1])
	require.NotEmpty(t, card.Order.Session)
	alias, err := enabled.Create(ctx, f.checkout(t, 50))
	require.NoError(t, err)
	require.Equal(t, card.Order, alias.Order)
	require.Len(t, openings, 2)

	localRequest := f.checkout(t, 125)
	f.gateway.openErr = errLost
	_, err = enabled.Create(ctx, localRequest)
	require.ErrorIs(t, err, errLost)
	require.Len(t, openings, 3)
	require.True(t, openings[2].LocalPayments)
	f.gateway.openErr = nil
	disabled := f.restart()
	local, err := disabled.Create(ctx, localRequest)
	require.NoError(t, err)
	require.Len(t, openings, 4)
	require.Equal(t, openings[2], openings[3])
	require.NotEmpty(t, local.Order.Session)
	alias, err = disabled.Create(ctx, f.checkout(t, 125))
	require.NoError(t, err)
	require.Equal(t, local.Order, alias.Order)
	require.Len(t, openings, 4)

	fresh, err := disabled.Create(ctx, f.checkout(t, 350))
	require.NoError(t, err)
	require.False(t, fresh.Order.LocalPayments)
	wrong := local.Order
	wrong.LocalPayments = false
	require.ErrorIs(t, f.store.Bind(ctx, wrong, f.clock.Now()), wallet.ErrMismatch)
	require.ErrorIs(t, f.store.Apply(ctx, wrong, f.paid()), wallet.ErrMismatch)
	_, err = f.db.On(ctx).ExecContext(ctx, `UPDATE wallet_orders SET local_payments=false WHERE id=$1`, local.Order.ID)
	require.ErrorContains(t, err, "Cannot change wallet terms")

	// The rollback switch preserves settlement for a previously published page.
	f.gateway.result = f.paid()
	require.NoError(t, disabled.Confirm(ctx, wallet.Notice{Order: local.Order.ID, Session: local.Order.Session}))
	paid, err := disabled.Create(ctx, localRequest)
	require.NoError(t, err)
	require.Equal(t, local.Order.ID, paid.Order.ID)
	require.Equal(t, local.Order.Quote, paid.Order.Quote)
	require.True(t, paid.Order.LocalPayments)
	require.Empty(t, paid.URL)
	f.balance(t, 125)
	require.ErrorContains(t, f.db.MigrateTo(ctx, migrations.FS, beforeLocalPayments), "Cannot remove local payment settings")
}

func TestPreRolloutWalletReservationStillOpensCardOnlyAfterUpgrade(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	require.NoError(t, f.db.MigrateTo(ctx, migrations.FS, beforeLocalPayments))
	in := f.checkout(t, 50)
	id := wallet.ID(uuid.NewString())
	at := f.clock.Now()
	_, err := f.db.On(ctx).ExecContext(ctx, `WITH previous AS (
		INSERT INTO wallet_orders(id,account_id,request_id,kind,quantity,cents,sku,agreed_at,state,check_at)
		VALUES ($1,$2,$3,'topup',$4,$5,'',$6,'pending',$7) RETURNING account_id,request_id,id
	)
	INSERT INTO wallet_requests(account_id,request_id,order_id) SELECT account_id,request_id,id FROM previous`,
		id, f.buyer.String(), in.RequestID, in.Quote.Quantity, in.Quote.Cents, at, at.Add(2*time.Hour))
	require.NoError(t, err)
	require.NoError(t, f.db.Migrate(ctx, migrations.FS))
	f.gateway.onOpen = func(o wallet.TopUp) { require.False(t, o.LocalPayments) }
	page, err := f.restart().WithLocalPayments(true).Create(ctx, in)
	require.NoError(t, err)
	require.Equal(t, id, page.Order.ID)
	require.False(t, page.Order.LocalPayments)
	require.NotEmpty(t, page.URL)
	require.NoError(t, f.db.MigrateTo(ctx, migrations.FS, beforeLocalPayments))
}
