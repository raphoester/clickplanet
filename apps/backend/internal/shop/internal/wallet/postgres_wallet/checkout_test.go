package postgres_wallet_test

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

const beforeWalletQuantity = 20261213063701

func TestOrderLimitRejectsOverflowAndProtectsLargerOrdersOnRollback(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	_, err := f.db.On(ctx).ExecContext(ctx, `INSERT INTO wallet_orders
		(id,account_id,request_id,kind,quantity,cents,sku,agreed_at,state,check_at)
		VALUES ($1,$2,$3,'topup',3001,6000,'',now(),'pending',now())`, uuid.NewString(), f.buyer.String(), uuid.NewString())
	require.ErrorContains(t, err, "wallet_orders_quantity_check")
	f.fund(t, 3000)
	require.ErrorContains(t, f.db.MigrateTo(ctx, migrations.FS, beforeWalletQuantity), "wallet_orders_quantity_check")
	var balance int64
	require.NoError(t, f.db.On(ctx).QueryRowContext(ctx, `SELECT sum(delta) FROM wallet_entries WHERE account_id=$1`, f.buyer.String()).Scan(&balance))
	require.Equal(t, int64(3000), balance)
}

// This checkout was already bound when the 250-Shekel pack left the catalog.
func (f fixture) legacyCheckout(t *testing.T) wallet.ID {
	t.Helper()
	ctx := t.Context()
	id := wallet.ID(uuid.NewString())
	_, err := f.db.On(ctx).ExecContext(ctx, `WITH old AS (
		INSERT INTO wallet_orders (id,account_id,request_id,kind,quantity,cents,sku,agreed_at,state,check_at,session_id)
		VALUES ($1,$2,$3,'topup',250,950,'',now(),'pending',now(),'cs_legacy')
		RETURNING account_id,request_id,id
	)
	INSERT INTO wallet_requests (account_id,request_id,order_id) SELECT account_id,request_id,id FROM old`,
		id, f.buyer.String(), uuid.NewString())
	require.NoError(t, err)
	return id
}

func TestRetiredPackCanSettleAndReplayButCannotBeSoldAgain(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	require.NoError(t, f.db.MigrateTo(ctx, migrations.FS, beforeWalletQuantity))
	id := f.legacyCheckout(t)
	require.NoError(t, f.db.Migrate(ctx, migrations.FS))
	o, err := f.store.Order(ctx, id)
	require.NoError(t, err)
	in := wallet.Checkout{Buyer: o.Buyer, RequestID: o.RequestID, Quote: o.Quote, StartsNow: true}
	_, err = f.Create(ctx, in)
	require.ErrorIs(t, err, wallet.ErrInvalid)
	f.gateway.result = f.paid()
	require.NoError(t, f.Confirm(ctx, wallet.Notice{Order: o.ID, Session: o.Session}))
	replay, err := f.restart().Create(ctx, in)
	require.NoError(t, err)
	require.Empty(t, replay.URL)
	require.Equal(t, wallet.Paid, replay.Order.State)
	require.Equal(t, o.Quote, replay.Order.Quote)
	f.balance(t, 250)
	in.RequestID = uuid.NewString()
	_, err = f.Create(ctx, in)
	require.ErrorIs(t, err, wallet.ErrInvalid)
	f.refunds(t, replay.Order, wallet.Refund{ID: "re_old", Cents: 190})
	f.balance(t, 200)
}

func TestConcurrentTabsKeepOneCheckoutAndEveryRetryKey(t *testing.T) {
	t.Run("sandbox", func(t *testing.T) { concurrentTabs(t, setup(t)) })
	t.Run("live", func(t *testing.T) { concurrentTabs(t, setupLive(t)) })
}

func concurrentTabs(t *testing.T, f fixture) {
	ctx := t.Context()
	const n = 10
	var wg sync.WaitGroup
	var requests [n]wallet.Checkout
	var pages [n]wallet.Page
	var errs [n]error
	for i := range n {
		requests[i] = f.checkout(t, 350)
		wg.Go(func() { pages[i], errs[i] = f.restart().Create(ctx, requests[i]) })
	}
	wg.Wait()
	for i, err := range errs {
		require.NoError(t, err)
		require.Equal(t, pages[0].Order.ID, pages[i].Order.ID)
		require.Equal(t, pages[0].Order.Session, pages[i].Order.Session)
		require.NotEmpty(t, pages[i].URL)
	}
	f.balance(t, 0)
	o := pages[0].Order
	other := orders.AccountID(uuid.New())
	_, err := f.Order(ctx, other, o.ID)
	require.ErrorIs(t, err, wallet.ErrUnknown)
	require.ErrorIs(t, f.Confirm(ctx, wallet.Notice{Order: o.ID, Session: "cs_other"}), wallet.ErrMismatch)
	f.gateway.result = f.paid()
	notice := wallet.Notice{Order: o.ID, Session: o.Session}
	for i := range n {
		wg.Go(func() { errs[i] = f.Confirm(ctx, notice) })
	}
	wg.Wait()
	for i, err := range errs {
		require.NoError(t, err)
		got, err := f.restart().Create(ctx, requests[i])
		require.NoError(t, err)
		require.Equal(t, wallet.Paid, got.Order.State)
		require.Equal(t, o.ID, got.Order.ID)
		require.Empty(t, got.URL)
	}
	f.balance(t, 350)
	req := requests[0]
	req.Quote = wallet.Packs()[0]
	_, err = f.Create(ctx, req)
	require.ErrorIs(t, err, wallet.ErrMismatch)
	spend := f.purchase("freeze", 5)
	spend.RequestID = req.RequestID
	_, err = f.Spend(ctx, spend)
	require.ErrorIs(t, err, wallet.ErrMismatch)
	req.Buyer = other
	page, err := f.Create(ctx, req)
	require.NoError(t, err)
	require.NotEqual(t, o.ID, page.Order.ID)
	activity, err := f.Activity(ctx, f.buyer)
	require.NoError(t, err)
	require.Len(t, activity, 1)
	require.Equal(t, int64(350), activity[0].Delta)
	require.Equal(t, uint32(980), activity[0].Cents)
}

func TestCheckoutRequiresCurrentPackOrExactShortfallAndSeparateSpend(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	in := f.checkout(t, 75)
	_, err := f.Create(ctx, in)
	require.ErrorIs(t, err, wallet.ErrInvalid)
	in.SKU = "unknown"
	_, err = f.Create(ctx, in)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	in.SKU = "frame.pl"
	in.Quote.Cents--
	_, err = f.Create(ctx, in)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	in.Quote.Cents++
	in.StartsNow = false
	_, err = f.Create(ctx, in)
	require.ErrorIs(t, err, wallet.ErrConsent)
	in.StartsNow = true
	page, err := f.Create(ctx, in)
	require.NoError(t, err)
	f.gateway.result = f.paid()
	o, err := f.Order(ctx, f.buyer, page.Order.ID)
	require.NoError(t, err)
	require.Equal(t, wallet.Paid, o.State)
	f.balance(t, 75)
	old, err := f.Create(ctx, in)
	require.NoError(t, err)
	require.Equal(t, o.ID, old.Order.ID)
	in.RequestID = uuid.NewString()
	_, err = f.Create(ctx, in)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	r, err := f.Spend(ctx, f.purchase("frame.pl", 75))
	require.NoError(t, err)
	require.Equal(t, wallet.Delivered, r.State)
	f.balance(t, 0)
}

func TestUnpublishedOrderExpiresWithoutReopeningOrLosingABinding(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	req := f.checkout(t, 350)
	f.gateway.openErr = errLost
	_, err := f.Create(ctx, req)
	require.ErrorIs(t, err, errLost)
	activity, err := f.Activity(ctx, f.buyer)
	require.NoError(t, err)
	require.Len(t, activity, 1)
	stale, err := f.Order(ctx, f.buyer, activity[0].ID)
	require.NoError(t, err)
	require.Empty(t, stale.Session)
	f.gateway.openErr = nil
	page, err := f.restart().Create(ctx, req)
	require.NoError(t, err)
	require.Equal(t, stale.ID, page.Order.ID)
	require.ErrorIs(t, f.store.Apply(ctx, stale, wallet.Result{State: wallet.Expired}), wallet.ErrMismatch)
	f.gateway.openErr = errLost
	req = f.checkout(t, 50)
	_, err = f.Create(ctx, req)
	require.ErrorIs(t, err, errLost)
	f.gateway.openErr = nil
	f.clock.Advance(90 * time.Minute)
	_, err = f.Create(ctx, req)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	f.clock.Advance(30 * time.Minute)
	f.gateway.result = f.paid()
	require.NoError(t, f.restart().Recover(ctx))
	f.balance(t, 350)
	expired, err := f.Create(ctx, req)
	require.NoError(t, err)
	require.Equal(t, wallet.Expired, expired.Order.State)
	require.Empty(t, expired.URL)
	expired.Order.Session = "cs_too_late"
	require.ErrorIs(t, f.store.Bind(ctx, expired.Order, expired.Order.AgreedAt), wallet.ErrMismatch)
}

func TestPaidConfirmationNeedsModeAndOriginalIntent(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	o := f.open(t, 350)
	paid := f.paid()
	notice := wallet.Notice{Order: o.ID, Session: o.Session}
	f.gateway.result = wallet.Result{State: wallet.Processing, Intent: paid.Intent}
	require.NoError(t, f.Confirm(ctx, notice))
	f.gateway.result = f.paid()
	require.ErrorIs(t, f.Confirm(ctx, notice), wallet.ErrMismatch)
	f.gateway.result = paid
	f.gateway.result.LiveMode = nil
	require.ErrorIs(t, f.Confirm(ctx, notice), wallet.ErrMismatch)
	live := true
	f.gateway.result.LiveMode = &live
	require.ErrorIs(t, f.Confirm(ctx, notice), wallet.ErrMismatch)
	f.balance(t, 0)
	f.gateway.result = paid
	f.gateway.result.RefundedCents = 140
	f.clock.Advance(3 * time.Minute)
	require.NoError(t, f.restart().Recover(ctx))
	f.balance(t, 300)
}

func TestCumulativeRefundAndLostDisputeCompensateOnlyOnce(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	o := f.open(t, 350)
	result := f.paid()
	for _, cents := range []uint32{1, 99, 95} {
		matched, err := f.Reverse(ctx, wallet.Reversal{Intent: result.Intent, Cents: cents, At: f.clock.Now()})
		require.NoError(t, err)
		require.False(t, matched)
	}
	f.balance(t, 0)
	f.gateway.result = result
	require.NoError(t, f.Confirm(ctx, wallet.Notice{Order: o.ID, Session: o.Session}))
	f.balance(t, 315) // floor(350 * 99 / 980) = 35.
	_, err := f.Spend(ctx, f.purchase("frame.pl", 75))
	require.NoError(t, err)
	for _, cents := range []uint32{100, 100, 140, 139, 140} {
		matched, err := f.Reverse(ctx, wallet.Reversal{Intent: result.Intent, Cents: cents, At: f.clock.Now()})
		require.NoError(t, err)
		require.True(t, matched)
	}
	f.balance(t, 225)
	for _, cents := range []uint32{0, 500, 980, 0} {
		_, err := f.Reverse(ctx, wallet.Reversal{Intent: result.Intent, Cents: cents, At: f.clock.Now()})
		require.NoError(t, err)
	}
	f.balance(t, -75)
	got, err := f.Order(ctx, f.buyer, o.ID)
	require.NoError(t, err)
	require.Equal(t, wallet.Reversed, got.State)
	require.Equal(t, o.Quote.Cents, got.RefundedCents)
	_, err = f.Spend(ctx, f.purchase("freeze", 5))
	require.ErrorIs(t, err, wallet.ErrInsufficient)
	var entries int
	require.NoError(t, f.db.On(ctx).QueryRowContext(ctx, `SELECT count(*) FROM wallet_entries WHERE order_id=$1`, o.ID).Scan(&entries))
	require.Equal(t, 5, entries) // Includes the 100-cent refund that revoked no additional units.
	f.fund(t, 350)
	f.balance(t, 275)
}

func TestReversalAndFirstConfirmationRace(t *testing.T) {
	t.Run("sandbox", func(t *testing.T) { raceReversal(t, setup(t)) })
	t.Run("live", func(t *testing.T) { raceReversal(t, setupLive(t)) })
}

func raceReversal(t *testing.T, f fixture) {
	ctx := t.Context()
	for i := range 5 {
		o := f.open(t, 50)
		f.gateway.result = f.paid()
		reversal := wallet.Reversal{Intent: f.gateway.result.Intent, Cents: o.Quote.Cents, At: f.clock.Now()}
		var confirmErr, reverseErr error
		var wg sync.WaitGroup
		wg.Go(func() { confirmErr = f.Confirm(ctx, wallet.Notice{Order: o.ID, Session: o.Session}) })
		wg.Go(func() { _, reverseErr = f.Reverse(ctx, reversal) })
		wg.Wait()
		require.NoError(t, confirmErr)
		require.NoError(t, reverseErr)
		f.balance(t, 0)
		paid, err := f.Order(ctx, f.buyer, o.ID)
		require.NoError(t, err)
		require.Equal(t, wallet.Reversed, paid.State, "race %d", i)
		require.False(t, paid.PaidAt.IsZero())
	}
}

func TestConcurrentVerificationKeepsLargestRefundWithoutRepostingCredit(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	o := f.open(t, 350)
	before := f.paid()
	after := before
	after.RefundedCents = 140
	require.NoError(t, f.store.Apply(ctx, o, before))
	require.NoError(t, f.store.Apply(ctx, o, after))
	require.NoError(t, f.store.Apply(ctx, o, before))
	f.balance(t, 300)
	paid, err := f.Order(ctx, f.buyer, o.ID)
	require.NoError(t, err)
	require.Equal(t, uint32(300), paid.NetCredited())
	activity, err := f.Activity(ctx, f.buyer)
	require.NoError(t, err)
	require.Len(t, activity, 1)
	require.Equal(t, int64(paid.NetCredited()), activity[0].Delta)
	require.Equal(t, uint32(840), activity[0].Cents)
	require.Equal(t, uint32(140), activity[0].RefundedCents)
	require.Equal(t, uint32(50), activity[0].RevokedShekels)
	after.RefundedCents = 980
	require.NoError(t, f.store.Apply(ctx, o, after))
	require.NoError(t, f.store.Apply(ctx, o, before))
	f.balance(t, 0)
	paid, err = f.Order(ctx, f.buyer, o.ID)
	require.NoError(t, err)
	require.Equal(t, wallet.Reversed, paid.State)
	require.Zero(t, paid.NetCredited())
	var entries int
	require.NoError(t, f.db.On(ctx).QueryRowContext(ctx, `SELECT count(*) FROM wallet_entries WHERE order_id=$1`, o.ID).Scan(&entries))
	require.Equal(t, 3, entries)
}

func TestRecoveryFindsAMissedRefundAndDisputeOnAPaidOrder(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	o := f.fund(t, 350)
	f.gateway.result.RefundedCents = 140
	f.clock.Advance(24 * time.Hour)
	require.NoError(t, f.restart().Recover(ctx))
	f.balance(t, 300)
	f.gateway.result.Disputed = true
	require.NoError(t, f.Recover(ctx))
	f.balance(t, 300)
	f.clock.Advance(24 * time.Hour)
	require.NoError(t, f.Recover(ctx))
	f.balance(t, 0)
	got, err := f.Order(ctx, f.buyer, o.ID)
	require.NoError(t, err)
	require.Equal(t, wallet.Reversed, got.State)
}

func TestRetryOfLostShortfallCannotSellAfterAnotherPurchase(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	in := f.checkout(t, 75)
	in.SKU = "frame.pl"
	f.gateway.openErr = errLost
	_, err := f.Create(ctx, in)
	require.ErrorIs(t, err, errLost)
	f.gateway.openErr = nil
	f.fund(t, 350)
	_, err = f.Spend(ctx, f.purchase("frame.pl", 75))
	require.NoError(t, err)
	page, err := f.restart().Create(ctx, in)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	require.Empty(t, page.URL)
	// Once the other balance is spent, the shortfall would fit again.
	// Ownership still forbids a second checkout.
	_, err = f.Spend(ctx, f.purchase("emotes.rivals", 50))
	require.NoError(t, err)
	flag := f.purchase("flag.week", 125)
	flag.Target, err = orders.ParseTarget("", "pl")
	require.NoError(t, err)
	_, err = f.Spend(ctx, flag)
	require.NoError(t, err)
	_, err = f.Reverse(ctx, wallet.Reversal{Intent: f.gateway.result.Intent, Cents: 280, At: f.clock.Now()})
	require.NoError(t, err)
	f.balance(t, 0)
	page, err = f.Create(ctx, in)
	require.ErrorIs(t, err, cosmetics.ErrOwned)
	require.Empty(t, page.URL)
}

func TestSettledReplaySurvivesCatalogRemovalButTermsStayFixed(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	in := f.checkout(t, 75)
	in.SKU = "frame.pl"
	page, err := f.Create(ctx, in)
	require.NoError(t, err)
	f.gateway.result = f.paid()
	paid, err := f.Order(ctx, f.buyer, page.Order.ID)
	require.NoError(t, err)
	require.Equal(t, wallet.Paid, paid.State)
	f.catalog = cosmetics.Catalog{}
	again, err := f.restart().Create(ctx, in)
	require.NoError(t, err)
	require.Equal(t, paid.ID, again.Order.ID)
	require.Empty(t, again.URL)
	in.Quote.Cents++
	_, err = f.Create(ctx, in)
	require.ErrorIs(t, err, wallet.ErrMismatch)
}

func TestFundingDuringProviderCallStopsAnObsoleteShortfallRedirect(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	pack := f.open(t, 350)
	f.gateway.onOpen = func(wallet.TopUp) {
		require.NoError(t, f.store.Apply(ctx, pack, f.paid()))
	}
	in := f.checkout(t, 75)
	in.SKU = "frame.pl"
	page, err := f.Create(ctx, in)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	require.Empty(t, page.URL)
	f.balance(t, 350)
}

func TestTwoOrdersCannotCreditTheSameIntent(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	a := f.open(t, 350)
	b := f.open(t, 125)
	paid := f.paid()
	require.NoError(t, f.store.Apply(ctx, a, paid))
	require.Error(t, f.store.Apply(ctx, b, paid))
	f.balance(t, 350)
	order, err := f.store.Order(ctx, b.ID)
	require.NoError(t, err)
	require.Equal(t, wallet.Pending, order.State)
	require.Empty(t, order.Intent)
}
