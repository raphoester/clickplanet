package postgres_wallet_test

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet/fulfillment"
)

func (f fixture) withdrawal(t *testing.T) (fulfillment.Withdrawn, *flagsv1.FlagApprovalWithdrawn, orders.Target, orders.Target) {
	t.Helper()
	submission, err := orders.ParseTarget(uuid.NewString(), "")
	require.NoError(t, err)
	flag, err := orders.ParseTarget("", "r-0000000001")
	require.NoError(t, err)
	return fulfillment.Withdrawn{Returns: wallet.FlagReturns{
		Tx: f.db, Store: f.store, Payments: postgres_payment_store.New(f.db), Live: f.LiveMode(), ModeKnown: true,
	}}, &flagsv1.FlagApprovalWithdrawn{SubmissionId: submission.Submission(), Flag: flag.Flag(), WithdrawnAt: timestamppb.New(f.clock.Now())}, submission, flag
}

func (f fixture) direct(t *testing.T, id payments.PaymentID, plan plans.Plan, target orders.Target, mode *bool, takenBack bool) {
	t.Helper()
	paid, _, err := payments.Pay(payments.Charged{
		ID: id, Order: orders.Snapshot{Buyer: f.buyer, Plan: plan, Target: target, AgreedAt: f.clock.Now()}, Intent: payments.IntentID("pi_" + id.String()),
		Amount: 123, Currency: "eur", At: f.clock.Now(), LiveMode: mode,
	})
	require.NoError(t, err)
	if takenBack {
		paid, _, _ = paid.TakenBack(f.clock.Now())
	}
	require.NoError(t, postgres_payment_store.New(f.db).Save(t.Context(), paid))
}

func TestDirectPurchasesUseOnlyTheCatalogInTheirOwnEnvironment(t *testing.T) {
	f := setupLive(t)
	ctx := t.Context()
	sub, event, submission, flag := f.withdrawal(t)
	other, err := orders.ParseTarget("", "r-0000000002")
	require.NoError(t, err)
	live, sandbox := true, false
	var unclassified *bool
	f.direct(t, "cs_week", plans.Week, submission, &live, false)
	f.direct(t, "in_month", plans.Month, flag, &live, false)
	f.direct(t, "in_year", plans.Year, flag, &live, false)
	f.direct(t, "in_refunded", plans.Year, flag, &live, true)
	f.direct(t, "in_sandbox", plans.Year, flag, &sandbox, false)
	f.direct(t, "in_old", plans.Year, flag, unclassified, false)
	f.direct(t, "in_other", plans.Month, other, &live, false)
	f.direct(t, "in_unlisted", plans.Month, flag, &live, false)
	event.GrantIds = []string{"stripe:cs_week", "stripe:in_month", "stripe:in_year", "stripe:in_refunded", "stripe:in_sandbox", "stripe:in_old", "stripe:in_other"}
	sub.Returns.ModeKnown = false
	require.NoError(t, sub.Handle(ctx, event))
	f.balance(t, 0)
	sub.Returns.ModeKnown = true
	for range 2 {
		require.NoError(t, sub.Handle(ctx, event))
	}
	f.balance(t, 3475)
	activity, err := f.store.Activity(ctx, f.buyer)
	require.NoError(t, err)
	values := make([]uint32, 0, len(activity))
	for _, entry := range activity {
		require.Equal(t, wallet.Refunded, entry.State)
		require.EqualValues(t, entry.ReturnedShekels, entry.Delta)
		values = append(values, entry.ReturnedShekels)
	}
	require.ElementsMatch(t, []uint32{125, 350, 3000}, values)
	paid, err := sub.Returns.Payments.Payment(ctx, "in_month")
	require.NoError(t, err)
	require.Equal(t, payments.Paid, paid.TakeSnapshot().State)
	_, err = f.db.On(ctx).ExecContext(ctx, "DELETE FROM wallet_direct_returns")
	require.ErrorContains(t, err, "Cannot change wallet")
}

func TestReplayAfterTheShopFailsHalfwayReturnsOnlyMissingPurchases(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	sub, event, submission, flag := f.withdrawal(t)
	f.fund(t, 1000)
	in := f.purchase("flag.week", 125)
	in.Target = submission
	first, err := f.Spend(ctx, in)
	require.NoError(t, err)
	in = f.purchase("flag.month", 350)
	in.Target = flag
	f.grants.err = errLost
	added, err := f.Spend(ctx, in)
	require.NoError(t, err)
	require.Equal(t, wallet.Processing, added.State)
	sandbox := false
	f.direct(t, "in_added", plans.Month, flag, &sandbox, false)
	event.GrantIds = []string{"shekels:" + string(first.ID), "shekels:" + string(added.ID), "stripe:in_added"}
	f.balance(t, 525)
	db := f.db.On(ctx)
	_, err = db.ExecContext(ctx, `CREATE TRIGGER unavailable BEFORE INSERT ON wallet_direct_returns
		FOR EACH ROW EXECUTE FUNCTION keep_wallet_history()`)
	require.NoError(t, err)
	require.ErrorContains(t, sub.Handle(ctx, event), "Cannot change wallet")
	f.balance(t, 1000)
	_, err = db.ExecContext(ctx, "DROP TRIGGER unavailable ON wallet_direct_returns")
	require.NoError(t, err)
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Go(func() { errs[i] = sub.Handle(ctx, event) })
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	f.balance(t, 1350)
	require.Empty(t, f.grants.revoked)
	var returns int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM wallet_entries WHERE reason='flag_withdrawn'").Scan(&returns))
	require.Equal(t, 2, returns)
}

func TestAnExistingWalletReturnAndAConcurrentRejectionDoNotPayTwice(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	sub, event, submission, _ := f.withdrawal(t)
	f.fund(t, 350)
	for range 2 {
		in := f.purchase("flag.week", 125)
		in.Target = submission
		order, err := f.Spend(ctx, in)
		require.NoError(t, err)
		event.GrantIds = append(event.GrantIds, "shekels:"+string(order.ID))
	}
	f.balance(t, 100)
	var wg sync.WaitGroup
	var manual, withdrawal error
	wg.Go(func() { manual = f.Reject(ctx, submission.Submission(), f.clock.Now()) })
	wg.Go(func() { withdrawal = sub.Handle(ctx, event) })
	wg.Wait()
	require.NoError(t, manual)
	require.NoError(t, withdrawal)
	require.NoError(t, sub.Handle(ctx, event))
	f.balance(t, 350)
	var count int
	require.NoError(t, f.db.On(ctx).QueryRowContext(ctx, "SELECT count(*) FROM wallet_entries WHERE reason IN ('refund','flag_withdrawn')").Scan(&count))
	require.Equal(t, 2, count)
}

func TestAProviderRefundInProgressIsSeenBeforeCreditingADirectPurchase(t *testing.T) {
	f := setupLive(t)
	ctx := t.Context()
	sub, event, submission, _ := f.withdrawal(t)
	live := true
	f.direct(t, "cs_original", plans.Week, submission, &live, false)
	event.GrantIds = []string{"stripe:cs_original"}
	done := make(chan error, 1)
	consumer := ctx
	require.NoError(t, f.db.InTx(ctx, func(ctx context.Context) error {
		payment, err := sub.Returns.Payments.OfIntent(ctx, "pi_cs_original")
		require.NoError(t, err)
		taken, _, changed := payment.TakenBack(f.clock.Now())
		require.True(t, changed)
		require.NoError(t, sub.Returns.Payments.Save(ctx, taken))
		go func() { done <- sub.Handle(consumer, event) }()
		return nil
	}))
	require.NoError(t, <-done)
	require.NoError(t, sub.Handle(ctx, event))
	f.balance(t, 0)
}
