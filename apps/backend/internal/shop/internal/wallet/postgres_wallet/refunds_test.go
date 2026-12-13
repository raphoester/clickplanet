package postgres_wallet_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func (f fixture) refunds(t *testing.T, order wallet.TopUp, refunds ...wallet.Refund) {
	t.Helper()
	matched, err := f.store.Reverse(t.Context(), wallet.Reversal{Intent: order.Intent, At: f.clock.Now(), Refunds: refunds})
	require.NoError(t, err)
	require.True(t, matched)
}

func (f fixture) checkPostings(t *testing.T, order wallet.TopUp, want ...[3]int) {
	t.Helper()
	rows, err := f.db.On(t.Context()).QueryContext(t.Context(), `SELECT refunded_cents,refund_delta_cents,delta
		FROM wallet_entries WHERE order_id=$1 AND reason='reversal' ORDER BY entry_id`, order.ID)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	got := make([][3]int, 0, len(want))
	for rows.Next() {
		var p [3]int
		require.NoError(t, rows.Scan(&p[0], &p[1], &p[2]))
		got = append(got, p)
	}
	require.NoError(t, rows.Err())
	require.Equal(t, want, got)
}

func TestPartialRefundFailurePreservesOtherIDsAndRoundsOnTheNetAmount(t *testing.T) {
	f := setupLive(t)
	ctx := t.Context()
	o := f.fund(t, 350)
	first := wallet.Refund{ID: "re_first", Cents: 1}
	second := wallet.Refund{ID: "re_second", Cents: 139}
	f.refunds(t, o, first)
	f.refunds(t, o, second)
	f.balance(t, 300)

	// A smaller snapshot, a pending-only result or a failed attempt with a
	// different ID proves nothing about either posted refund.
	f.refunds(t, o, first)
	f.refunds(t, o, wallet.Refund{ID: "re_other", Cents: 139, Failed: true})
	require.NoError(t, f.store.Apply(ctx, o, f.gateway.result))
	f.balance(t, 300)
	first.Failed = true
	f.refunds(t, o, first)
	f.balance(t, 301)
	activity, err := f.Activity(ctx, f.buyer)
	require.NoError(t, err)
	require.Len(t, activity, 1)
	require.EqualValues(t, 139, activity[0].RefundedCents)
	require.EqualValues(t, 49, activity[0].RevokedShekels)
	require.EqualValues(t, 841, activity[0].Cents)
	require.EqualValues(t, 301, activity[0].Delta)

	retry := wallet.Refund{ID: "re_retry", Cents: 1}
	f.refunds(t, o, first, second, retry)
	second.Failed = true
	f.refunds(t, o, second)
	retry.Failed = true
	f.refunds(t, o, retry)
	f.balance(t, 350)
	f.checkPostings(t, o, [3]int{1, 1, 0}, [3]int{140, 139, -50}, [3]int{139, -1, 1},
		[3]int{140, 1, -1}, [3]int{1, -139, 50}, [3]int{0, -1, 0})
}

func TestConcurrentNoticesAndStaleVerificationsCompensateExactlyOnce(t *testing.T) {
	f := setupLive(t)
	ctx := t.Context()
	o := f.open(t, 50)
	stale := f.paid()
	stale.Refunds = []wallet.Refund{{ID: "re_full", Cents: 200}}
	stale.RefundedCents = 200
	require.NoError(t, f.store.Apply(ctx, o, stale))
	f.balance(t, 0)
	failed := stale
	failed.Refunds = []wallet.Refund{{ID: "re_full", Cents: 200, Failed: true}}
	failed.RefundedCents = 0

	var wg sync.WaitGroup
	var errs [12]error
	for i := range errs {
		wg.Go(func() {
			result := stale
			if i%2 == 0 {
				result = failed
			}
			if i%4 < 2 {
				errs[i] = f.store.Apply(ctx, o, result)
				return
			}
			_, errs[i] = f.store.Reverse(ctx, wallet.Reversal{Intent: result.Intent, Refunds: result.Refunds, At: stale.PaidAt})
		})
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	require.NoError(t, f.store.Apply(ctx, o, stale))
	f.balance(t, 50)
	paid, err := f.store.Order(ctx, o.ID)
	require.NoError(t, err)
	require.Equal(t, wallet.Paid, paid.State)
	require.Zero(t, paid.RefundedCents)
	require.True(t, stale.PaidAt.Equal(paid.PaidAt))
	f.refunds(t, paid, wallet.Refund{ID: "re_replacement", Cents: 200})
	require.NoError(t, f.store.Apply(ctx, o, failed))
	f.balance(t, 0)
	f.checkPostings(t, o, [3]int{200, 200, -50}, [3]int{0, -200, 50}, [3]int{200, 200, -50})
}

func TestEarlyFailureSuppressesAStaleSuccessInItsModeOnly(t *testing.T) {
	f := setupLive(t)
	ctx := t.Context()
	o := f.open(t, 350)
	result := f.paid()
	canceled := wallet.Refund{ID: "re_canceled", Cents: 840, Failed: true}
	other := wallet.Refund{ID: "re_other", Cents: 140}
	event := wallet.Reversal{Intent: result.Intent, At: f.clock.Now(), Charge: "ch_early"}
	f.gateway.refund = func(string, payments.IntentID) ([]wallet.Refund, error) {
		return []wallet.Refund{canceled, other}, nil
	}
	matched, err := f.Reverse(ctx, event)
	require.NoError(t, err)
	require.False(t, matched)
	other.Failed = true
	matched, err = f.store.InMode(false).Reverse(ctx, wallet.Reversal{Intent: result.Intent, At: event.At, Refunds: []wallet.Refund{other}})
	require.NoError(t, err)
	require.False(t, matched)
	canceled.Failed = false
	result.Refunds, result.RefundedCents = []wallet.Refund{canceled}, 840
	require.NoError(t, f.store.Apply(ctx, o, result))
	f.balance(t, 300)
	f.checkPostings(t, o, [3]int{140, 140, -50})
}

func TestRecoveryRetriesAFailedCorrectionAfterFullReversalAndSpend(t *testing.T) {
	f := setupLive(t)
	ctx := t.Context()
	o := f.fund(t, 50)
	_, err := f.Spend(ctx, f.purchase("freeze", 5))
	require.NoError(t, err)
	refund := wallet.Refund{ID: "re_full", Cents: 200}
	f.refunds(t, o, refund)
	f.balance(t, -5)
	refund.Failed = true
	f.gateway.result.Refunds = []wallet.Refund{refund}
	db := f.db.On(ctx)
	_, err = db.ExecContext(ctx, `CREATE TRIGGER reject_correction BEFORE INSERT ON wallet_entries
		FOR EACH ROW WHEN (NEW.refund_delta_cents<0) EXECUTE FUNCTION keep_wallet_history()`)
	require.NoError(t, err)
	f.clock.Advance(24 * time.Hour)
	require.ErrorContains(t, f.restart().Recover(ctx), "Cannot change wallet")
	f.balance(t, -5)
	var failed bool
	require.NoError(t, db.QueryRowContext(ctx, `SELECT failed FROM wallet_refunds`).Scan(&failed))
	require.False(t, failed, "the failed posting must roll back its evidence too")
	_, err = db.ExecContext(ctx, `DROP TRIGGER reject_correction ON wallet_entries`)
	require.NoError(t, err)
	f.clock.Advance(24*time.Hour - time.Second)
	require.NoError(t, f.Recover(ctx))
	f.balance(t, -5)
	f.clock.Advance(time.Second)
	require.NoError(t, f.restart().Recover(ctx))
	f.balance(t, 45)
	require.NoError(t, f.Confirm(ctx, wallet.Notice{Order: o.ID, Session: o.Session}))
	f.checkPostings(t, o, [3]int{200, 200, -50}, [3]int{0, -200, 50})
	require.Len(t, f.grants.attempts, 1)
}

func TestFullyReversedPaymentsShareThePaidRecoveryLimit(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	for i := range 9 {
		o := f.fund(t, 50)
		f.refunds(t, o, wallet.Refund{ID: fmt.Sprintf("re_%d", i), Cents: 200})
	}
	f.fund(t, 350)
	pending := f.open(t, 50)
	f.clock.Advance(24 * time.Hour)
	work, err := f.store.Due(ctx, f.clock.Now())
	require.NoError(t, err)
	require.Len(t, work, 9)
	require.Contains(t, work, wallet.Work{ID: pending.ID, Buyer: f.buyer})
	work, err = f.store.Due(ctx, f.clock.Now())
	require.NoError(t, err)
	require.Len(t, work, 2)
	work, err = f.store.Due(ctx, f.clock.Now())
	require.NoError(t, err)
	require.Empty(t, work)
}

func TestLostDisputesSurviveFailedRefundsAndStaleLookups(t *testing.T) {
	for _, path := range []string{"before payment", "after full refund", "recovery"} {
		t.Run(path, func(t *testing.T) {
			f := setupLive(t)
			ctx := t.Context()
			o := f.open(t, 50)
			result := f.paid()
			refund := wallet.Refund{ID: "re_lost", Cents: 200}
			loss := wallet.Reversal{Intent: result.Intent, At: f.clock.Now()}
			if path == "before payment" {
				matched, err := f.Reverse(ctx, loss)
				require.NoError(t, err)
				require.False(t, matched)
			}
			result.RefundedCents, result.Refunds = 200, []wallet.Refund{refund}
			require.NoError(t, f.store.Apply(ctx, o, result))
			switch path {
			case "after full refund":
				matched, err := f.Reverse(ctx, loss)
				require.NoError(t, err)
				require.True(t, matched)
			case "recovery":
				f.gateway.result = result
				f.gateway.result.Disputed = true
				f.clock.Advance(24 * time.Hour)
				require.NoError(t, f.Recover(ctx))
			}
			refund.Failed = true
			result.Refunds, result.RefundedCents = []wallet.Refund{refund}, 0
			f.gateway.result = result
			require.NoError(t, f.restart().Confirm(ctx, wallet.Notice{Order: o.ID, Session: o.Session}))
			require.NoError(t, f.store.Apply(ctx, o, result))
			f.balance(t, 0)
			f.checkPostings(t, o, [3]int{200, 200, -50})
		})
	}
}

func TestRefundIdentityConflictsRejectTheEntireBatch(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	o := f.fund(t, 50)
	posted := wallet.Refund{ID: "re_first", Cents: 90}
	f.refunds(t, o, posted)
	wrongAmount := wallet.Refund{ID: posted.ID, Cents: 89, Failed: true}
	unrelated := wallet.Refund{ID: "re_other", Cents: 10}
	for _, evidence := range [][]wallet.Refund{
		{unrelated, wrongAmount}, {posted, posted}, {{ID: "re_zero"}}, {{Cents: 1}}, {{ID: "re_too_much", Cents: 111}},
	} {
		_, err := f.store.Reverse(ctx, wallet.Reversal{Intent: o.Intent, At: f.clock.Now(), Refunds: evidence})
		require.ErrorIs(t, err, wallet.ErrMismatch)
	}
	posted.Failed = true
	_, err := f.store.Reverse(ctx, wallet.Reversal{Intent: "pi_another", At: f.clock.Now(), Refunds: []wallet.Refund{posted}})
	require.ErrorIs(t, err, wallet.ErrMismatch)
	require.NoError(t, f.store.Apply(ctx, o, f.gateway.result))
	f.balance(t, 28)
	f.refunds(t, o, posted)
	f.balance(t, 50)
	f.checkPostings(t, o, [3]int{90, 90, -22}, [3]int{0, -90, 22})
	require.ErrorContains(t, f.db.MigrateTo(ctx, migrations.FS, beforeWalletMode), "Cannot discard Shekel refund evidence")
}

func TestLegacyCumulativeAmountsRemainAFloorWithoutMatchingRefundIDs(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	id := f.legacyCheckout(t)
	o, err := f.store.Order(ctx, id)
	require.NoError(t, err)
	require.NoError(t, f.store.Apply(ctx, o, f.paid()))
	o, err = f.store.Order(ctx, id)
	require.NoError(t, err)
	require.NoError(t, f.db.MigrateTo(ctx, migrations.FS, beforeWalletMode))
	// The old verifier could post without a webhook. The last cent changed
	// only the receipt, and the two earlier dates are out of order.
	db := f.db.On(ctx)
	_, err = db.ExecContext(ctx, `UPDATE wallet_orders SET refunded_cents=101 WHERE id=$1`, o.ID)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO wallet_entries(account_id,order_id,reason,delta,refunded_cents,recorded_at)
		VALUES ($1,$2,'reversal',-10,38,now()), ($1,$2,'reversal',-16,100,now()-interval '1 day')`, o.Buyer.String(), o.ID)
	require.NoError(t, err)
	require.NoError(t, f.db.Migrate(ctx, migrations.FS))
	var cents, units, count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT sum(refund_delta_cents),sum(delta),count(*) FROM wallet_entries
		WHERE reason='reversal' AND (refunded_cents,refund_delta_cents) IN ((38,38),(100,62),(101,1))`).Scan(&cents, &units, &count))
	require.Equal(t, 101, cents)
	require.Equal(t, -26, units)
	require.Equal(t, 3, count)

	f.refunds(t, o, wallet.Refund{ID: "re_failed", Cents: 101, Failed: true})
	f.balance(t, 224)
	f.refunds(t, o, wallet.Refund{ID: "re_later", Cents: 190})
	f.balance(t, 200)
	f.refunds(t, o, wallet.Refund{ID: "re_later", Cents: 190, Failed: true})
	f.balance(t, 224)
	_, err = db.ExecContext(ctx, `UPDATE wallet_entries SET refund_delta_cents=0`)
	require.ErrorContains(t, err, "Cannot change wallet")
	_, err = db.ExecContext(ctx, `INSERT INTO wallet_entries(account_id,order_id,reason,delta,recorded_at)
		VALUES ($1,$2,'credit',250,now())`, o.Buyer.String(), o.ID)
	require.ErrorContains(t, err, "wallet_single_posting")
}
