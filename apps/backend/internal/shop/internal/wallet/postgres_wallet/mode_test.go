package postgres_wallet_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics/postgres_cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

const beforeWalletMode = 20261212232016

func TestExistingWalletHistoryRemainsSandboxAfterMigration(t *testing.T) {
	ctx := t.Context()
	f := setup(t)
	f.fund(t, 350)
	purchase := f.purchase("freeze", 5)
	spend, err := f.Spend(ctx, purchase)
	require.NoError(t, err)
	pending := f.open(t, 50)
	payment := f.paid()
	_, err = f.Reverse(ctx, wallet.Reversal{Intent: payment.Intent, Cents: 100, At: f.clock.Now()})
	require.NoError(t, err)
	// Recreate the pre-upgrade schema with both order kinds and a reversal
	// waiting for its first confirmation. The old writer stored no mode.
	require.NoError(t, f.db.MigrateTo(ctx, migrations.FS, beforeWalletMode))
	require.NoError(t, f.db.Migrate(ctx, migrations.FS))
	require.NoError(t, f.store.CheckMode(ctx, false))
	require.ErrorIs(t, f.store.InMode(true).CheckMode(ctx, true), wallet.ErrUnavailable)
	f.gateway.result = payment
	f.taxCode = "txcd_87654321"
	restarted := f.restart()
	paid, err := restarted.Order(ctx, f.buyer, pending.ID)
	require.NoError(t, err)
	require.False(t, paid.LiveMode)
	require.Empty(t, paid.TaxCode)
	require.EqualValues(t, 100, paid.RefundedCents)
	again, err := restarted.Spend(ctx, purchase)
	require.NoError(t, err)
	require.Equal(t, spend.ID, again.ID)
	require.False(t, again.LiveMode)
	require.Len(t, f.grants.attempts, 1)
	f.balance(t, 370)
}

func TestLiveWalletKeepsPreviousDirectSalesAndRejectsOppositeOrders(t *testing.T) {
	ctx := t.Context()
	f := setupLive(t)
	db := f.db.On(ctx)
	_, err := db.ExecContext(ctx, `INSERT INTO payments
		(id,account_id,plan,target_kind,target,agreed_at,intent,amount,currency,state,paid_at,decided_at,livemode)
		VALUES ('cs_week',$1,'week','flag','fr',now(),'pi_legacy',400,'eur','paid',now(),now(),true),
		('cs_old',$1,'week','flag','pl',now(),'pi_old',400,'eur','paid',now(),now(),NULL)`, f.buyer.String())
	require.NoError(t, err)
	direct := postgres_cosmetics.New(f.db).InMode(true)
	_, err = direct.Reserve(ctx, cosmetics.Order{
		ID: cosmetics.OrderID(uuid.NewString()), Buyer: f.buyer, Offer: f.catalog.Offers(f.clock.Now())[1],
		AgreedAt: f.clock.Now(), State: cosmetics.Pending, LiveMode: true,
	})
	require.NoError(t, err)
	require.NoError(t, f.store.CheckMode(ctx, true))
	require.ErrorIs(t, f.store.InMode(false).CheckMode(ctx, false), wallet.ErrUnavailable)
	f.fund(t, 350)
	_, err = f.Spend(ctx, f.purchase("pack.pl", 125))
	require.ErrorIs(t, err, cosmetics.ErrReserved)
	f.balance(t, 350)
	require.NoError(t, f.store.CheckMode(ctx, true))
	// Even a stray unpaid reservation in another mode must prevent startup.
	_, err = db.ExecContext(ctx, `INSERT INTO wallet_orders
		(id,account_id,request_id,kind,quantity,cents,sku,agreed_at,state,check_at)
		VALUES ($1,$2,$3,'topup',50,200,'',now(),'pending',now())`, uuid.NewString(), f.buyer.String(), uuid.NewString())
	require.NoError(t, err)
	require.ErrorIs(t, f.store.CheckMode(ctx, true), wallet.ErrUnavailable)
	require.ErrorContains(t, f.db.MigrateTo(ctx, migrations.FS, beforeWalletMode), "Cannot remove mode")
}

func TestLivePaymentRequiresOriginalModeAndTaxCodeEvenWhenFundingIsPaused(t *testing.T) {
	ctx := t.Context()
	f := setupLive(t)
	req := f.checkout(t, 350)
	unconfigured := wallet.New(f.clock, f.catalog, f.store, f.gateway, f.grants)
	require.False(t, unconfigured.LiveMode())
	require.Empty(t, unconfigured.Offers())
	_, err := unconfigured.Create(ctx, req)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	paused := unconfigured.InMode(true)
	require.NotEmpty(t, paused.Offers())
	_, err = paused.Create(ctx, req)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	f.gateway.openErr = errLost
	_, err = f.Create(ctx, req)
	require.ErrorIs(t, err, errLost)
	f.gateway.openErr = nil
	originalCode := f.taxCode
	f.taxCode = "txcd_22222222"
	page, err := f.restart().Create(ctx, req)
	require.NoError(t, err)
	order := page.Order
	require.True(t, order.LiveMode)
	require.Equal(t, originalCode, order.TaxCode)
	sandbox := f.store.InMode(false)
	payment := f.paid()
	reversal := wallet.Reversal{Intent: payment.Intent, Cents: order.Quote.Cents, At: f.clock.Now()}
	matched, err := sandbox.Reverse(ctx, reversal)
	require.NoError(t, err)
	require.False(t, matched)
	wrong := order
	wrong.LiveMode = false
	require.ErrorIs(t, f.store.Bind(ctx, wrong, f.clock.Now()), wallet.ErrMismatch)
	require.ErrorIs(t, f.store.Apply(ctx, wrong, payment), wallet.ErrMismatch)
	wrong = order
	wrong.TaxCode = "txcd_11111111"
	require.ErrorIs(t, f.store.Bind(ctx, wrong, f.clock.Now()), wallet.ErrMismatch)
	require.ErrorIs(t, f.store.Apply(ctx, wrong, payment), wallet.ErrMismatch)
	f.gateway.result = payment
	for _, mode := range []*bool{nil, new(false)} {
		f.gateway.result.LiveMode = mode
		require.ErrorIs(t, paused.Confirm(ctx, wallet.Notice{Order: order.ID, Session: order.Session}), wallet.ErrMismatch)
	}
	f.balance(t, 0)
	f.gateway.result = payment
	f.clock.Advance(3 * time.Minute)
	require.NoError(t, paused.Recover(ctx))
	f.balance(t, 350)
	_, err = sandbox.Reverse(ctx, reversal)
	require.ErrorIs(t, err, wallet.ErrMismatch)
	replay, err := f.restart().Create(ctx, req)
	require.NoError(t, err)
	require.Equal(t, order.ID, replay.Order.ID)
	require.Equal(t, order.TaxCode, replay.Order.TaxCode)
	require.Empty(t, replay.URL)
	spend := f.purchase("freeze", 5)
	receipt, err := paused.Spend(ctx, spend)
	require.NoError(t, err)
	require.True(t, receipt.LiveMode)
	_, err = sandbox.Receipt(ctx, f.buyer, spend.RequestID)
	require.ErrorIs(t, err, wallet.ErrMismatch)
	require.ErrorIs(t, sandbox.CheckMode(ctx, false), wallet.ErrUnavailable)
	_, err = paused.Reverse(ctx, reversal)
	require.NoError(t, err)
	f.balance(t, -5)
}

func TestRefundsRecordEachHigherCentTotalOnceBeforeAWholeUnitIsRevoked(t *testing.T) {
	ctx := t.Context()
	f := setup(t)
	order := f.fund(t, 50)
	at := f.clock.Now().Add(time.Hour)
	for i, cents := range []uint32{1, 1, 3, 2, 4, 3} {
		_, err := f.Reverse(ctx, wallet.Reversal{Intent: order.Intent, Cents: cents, At: at.Add(time.Duration(i) * time.Hour)})
		require.NoError(t, err)
	}
	f.balance(t, 49)
	var count, zeros, lastZero int
	err := f.db.On(ctx).QueryRowContext(ctx, `SELECT count(*), count(*) FILTER (WHERE delta=0),
		max(refunded_cents) FILTER (WHERE delta=0) FROM wallet_entries WHERE order_id=$1 AND reason='reversal'`,
		order.ID).Scan(&count, &zeros, &lastZero)
	require.NoError(t, err)
	require.Equal(t, 3, count)
	require.Equal(t, 2, zeros)
	require.Equal(t, 3, lastZero)
	require.ErrorContains(t, f.db.MigrateTo(ctx, migrations.FS, beforeWalletMode), "Cannot discard fractional")
}

func TestRefundsPostAtDatabaseInsertionEvenForLastMonthsNotices(t *testing.T) {
	ctx := t.Context()
	f := setupLive(t)
	db := f.db.On(ctx)
	var started time.Time
	require.NoError(t, db.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&started))
	now := started.UTC()
	lastMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).Add(-time.Hour)
	f.clock = cptime.NewFixedClock(lastMonth.Add(-time.Hour))
	f.Service = f.restart()
	order := f.open(t, 350)
	payment := f.paid()
	event := wallet.Reversal{Charge: "ch_original", Intent: payment.Intent, At: lastMonth}
	var succeeded []wallet.Refund
	var failure error
	f.gateway.refund = func(charge string, intent payments.IntentID) ([]wallet.Refund, error) {
		require.Equal(t, event.Charge, charge)
		require.Equal(t, payment.Intent, intent)
		return succeeded, failure
	}
	// No provider, an unavailable provider and only pending refunds must
	// never create a zero-cent watermark, which would mean a full loss.
	without := wallet.New(f.clock, f.catalog, f.store, nil, nil).InMode(true)
	_, err := without.Reverse(ctx, event)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	_, err = f.store.Reverse(ctx, event)
	require.ErrorIs(t, err, wallet.ErrMismatch)
	failure = errLost
	_, err = f.Reverse(ctx, event)
	require.ErrorIs(t, err, errLost)
	failure = nil
	matched, err := f.Reverse(ctx, event)
	require.NoError(t, err)
	require.False(t, matched)
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM wallet_reversals`).Scan(&count))
	require.Zero(t, count)

	// The first succeeded cent precedes settlement. The next refund arrives
	// by webhook, then a missed higher amount is discovered in recovery.
	succeeded = []wallet.Refund{{ID: "re_first", Cents: 1}}
	matched, err = f.Reverse(ctx, event)
	require.NoError(t, err)
	require.False(t, matched)
	f.gateway.result = payment
	require.NoError(t, f.Confirm(ctx, wallet.Notice{Order: order.ID, Session: order.Session}))
	f.balance(t, 350)
	succeeded = append(succeeded, wallet.Refund{ID: "re_second", Cents: 139})
	event.At = lastMonth.Add(-time.Minute)
	matched, err = f.Reverse(ctx, event)
	require.NoError(t, err)
	require.True(t, matched)
	f.balance(t, 300)
	f.gateway.result.RefundedCents = 280
	f.clock.Advance(24 * time.Hour)
	require.NoError(t, f.restart().Recover(ctx))
	f.balance(t, 250)
	succeeded = succeeded[:1]
	_, err = f.Reverse(ctx, wallet.Reversal{Charge: event.Charge, Intent: event.Intent, At: lastMonth})
	require.NoError(t, err)
	f.balance(t, 250)
	var signed time.Time
	require.NoError(t, db.QueryRowContext(ctx, `SELECT observed_at FROM wallet_refunds WHERE cents=139`).Scan(&signed))
	require.True(t, event.At.Equal(signed))

	// A lost dispute carries no charge lookup. Only the remaining balance
	// is revoked, once, regardless of which event arrives last.
	failure = errLost
	for range 2 {
		_, err = f.Reverse(ctx, wallet.Reversal{Intent: event.Intent, At: lastMonth})
		require.NoError(t, err)
	}
	f.balance(t, 0)
	var posted bool
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*),
		bool_and(recorded_at >= $2 AND recorded_at <= clock_timestamp())
		FROM wallet_entries WHERE order_id=$1 AND reason='reversal'`, order.ID, started).Scan(&count, &posted))
	require.Equal(t, 4, count)
	require.True(t, posted)
}
