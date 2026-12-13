package postgres_wallet_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics/postgres_cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func TestSpendOnlyAcceptsServerOffersAndExplicitAgreement(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	f.fund(t, 350)
	in := f.purchase("freeze", 1)
	_, err := f.Spend(ctx, in)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	in.Cost = 5
	in.StartsNow = false
	_, err = f.Spend(ctx, in)
	require.ErrorIs(t, err, wallet.ErrConsent)
	in.StartsNow = true
	in.RequestID = "reused"
	_, err = f.Spend(ctx, in)
	require.ErrorIs(t, err, wallet.ErrInvalid)
	_, err = f.Spend(ctx, f.purchase("bonus", 5))
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	_, err = f.Spend(ctx, f.purchase("flag.week", 125))
	require.ErrorIs(t, err, wallet.ErrInvalid)
	in = f.purchase("freeze", 5)
	in.Target, err = orders.ParseTarget("", "pl")
	require.NoError(t, err)
	_, err = f.Spend(ctx, in)
	require.ErrorIs(t, err, wallet.ErrInvalid)
	f.balance(t, 350)
	require.Empty(t, f.grants.attempts)
}

func TestWalletAndLegacyCosmeticGrantsExcludeOverlappingItems(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	o := f.fund(t, 350)
	legacy := postgres_cosmetics.New(f.db)
	req := cosmetics.Order{
		ID: cosmetics.OrderID(uuid.NewString()), Buyer: f.buyer, Offer: f.catalog.Offers(f.clock.Now())[1],
		AgreedAt: f.clock.Now(), State: cosmetics.Pending,
	}
	old, err := legacy.Reserve(ctx, req)
	require.NoError(t, err)
	buy := f.purchase("pack.pl", 125)
	_, err = f.Spend(ctx, buy)
	require.ErrorIs(t, err, cosmetics.ErrReserved)
	f.balance(t, 350)
	require.NoError(t, legacy.Apply(ctx, old, cosmetics.Result{State: cosmetics.Expired}))
	r, err := f.Spend(ctx, buy)
	require.NoError(t, err)
	require.Equal(t, wallet.Delivered, r.State)
	f.balance(t, 225)
	again, err := f.restart().Spend(ctx, buy)
	require.NoError(t, err)
	require.Equal(t, r.ID, again.ID)
	_, err = f.Spend(ctx, f.purchase("frame.pl", 75))
	require.ErrorIs(t, err, cosmetics.ErrOwned)
	_, err = legacy.Reserve(ctx, req)
	require.ErrorIs(t, err, cosmetics.ErrOwned)
	_, err = f.Reverse(ctx, wallet.Reversal{Intent: o.Intent, Cents: o.Quote.Cents, At: f.clock.Now()})
	require.NoError(t, err)
	f.balance(t, -125)
	require.NoError(t, legacy.Equip(ctx, f.buyer, cosmetics.Frame, "frame.pl"))
	require.NoError(t, legacy.Equip(ctx, f.buyer, cosmetics.EmotePack, "emotes.pl"))
	require.NoError(t, legacy.Equip(ctx, f.buyer, cosmetics.Effect, "effect.pl"))
	db := f.db.On(ctx)
	_, err = db.ExecContext(ctx, `UPDATE cosmetic_items SET wallet_order_id=NULL`)
	require.ErrorContains(t, err, "cosmetic_items_one_source")
	_, err = db.ExecContext(ctx, `UPDATE cosmetic_items SET account_id=$1`, uuid.NewString())
	require.ErrorContains(t, err, "cosmetic_items_wallet_fk")
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM cosmetic_orders`).Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM cosmetic_items WHERE wallet_order_id=$1 AND worn`, r.ID).Scan(&count))
	require.Equal(t, 3, count)
}

func TestCompetingSpendsCannotOverdrawOrChargeForAGift(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	f.fund(t, 350)
	db := f.db.On(ctx)
	_, err := db.ExecContext(ctx, `INSERT INTO cosmetic_gifts(account_id,product_id,reason) VALUES ($1,'pack.pl','gift')`, f.buyer.String())
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO cosmetic_items(account_id,item_id,slot,gift_product_id) VALUES ($1,'effect.pl','effect','pack.pl')`, f.buyer.String())
	require.NoError(t, err)
	_, err = f.Spend(ctx, f.purchase("pack.pl", 125))
	require.ErrorIs(t, err, cosmetics.ErrOwned)
	f.balance(t, 350)
	_, err = f.Reverse(ctx, wallet.Reversal{Intent: f.gateway.result.Intent, Cents: 840, At: f.clock.Now()})
	require.NoError(t, err)
	f.balance(t, 50)
	const n = 20
	var wg sync.WaitGroup
	var errs [n]error
	var receipts [n]wallet.Receipt
	for i := range n {
		wg.Go(func() {
			service := wallet.New(f.clock, f.catalog, f.store, f.gateway, &grants{})
			receipts[i], errs[i] = service.Spend(ctx, f.purchase("freeze", 5))
		})
	}
	wg.Wait()
	delivered := 0
	for i, err := range errs {
		if errors.Is(err, wallet.ErrInsufficient) {
			continue
		}
		require.NoError(t, err)
		require.Equal(t, wallet.Delivered, receipts[i].State)
		delivered++
	}
	require.Equal(t, 10, delivered)
	f.balance(t, 0)
}

func TestLostDeliveryReplyRetriesSameGrantAndRefundsOnceOnRefusal(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	f.fund(t, 50)
	f.grants.err = errLost
	in := f.purchase("freeze", 5)
	r, err := f.Spend(ctx, in)
	require.NoError(t, err)
	require.Equal(t, wallet.Processing, r.State)
	f.balance(t, 45)
	other := orders.AccountID(uuid.New())
	_, err = f.Receipt(ctx, other, in.RequestID)
	require.ErrorIs(t, err, wallet.ErrUnknown)
	again, err := f.restart().Spend(ctx, in)
	require.NoError(t, err)
	require.Equal(t, r.ID, again.ID)
	require.Len(t, f.grants.attempts, 1)
	in.SKU, in.Cost = "frame.pl", 75
	_, err = f.Spend(ctx, in)
	require.ErrorIs(t, err, wallet.ErrMismatch)
	f.grants.err = nil
	f.grants.refused = true
	f.clock.Advance(2 * time.Minute)
	require.NoError(t, f.restart().Recover(ctx))
	require.Equal(t, []wallet.Delivery{r.Delivery(), r.Delivery()}, f.grants.attempts)
	f.balance(t, 50)
	got, err := f.Receipt(ctx, f.buyer, in.RequestID)
	require.NoError(t, err)
	require.Equal(t, wallet.Refunded, got.State)
	require.NoError(t, f.store.Finish(ctx, r.Delivery(), wallet.Refunded, f.clock.Now()))
	require.NoError(t, f.store.Finish(ctx, r.Delivery(), wallet.Delivered, f.clock.Now()))
	f.balance(t, 50)
	history, err := f.Activity(ctx, f.buyer)
	require.NoError(t, err)
	require.Len(t, history, 2)
	var returned uint32
	for _, entry := range history {
		if entry.ID == got.ID {
			require.Zero(t, entry.Delta)
			returned = entry.ReturnedShekels
		} else {
			require.Zero(t, entry.ReturnedShekels)
		}
	}
	require.Equal(t, got.Cost, returned)
	f.clock.Advance(time.Hour)
	require.NoError(t, f.restart().Recover(ctx))
	require.Len(t, f.grants.attempts, 2)
}

func TestRejectedSubmissionRestoresPendingAndDeliveredButNotAnAppeal(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	f.fund(t, 350)
	submission := uuid.NewString()
	target, err := orders.ParseTarget(submission, "")
	require.NoError(t, err)
	buy := func() wallet.Purchase {
		in := f.purchase("flag.week", 125)
		in.Target = target
		return in
	}
	delivered, err := f.Spend(ctx, buy())
	require.NoError(t, err)
	require.Equal(t, wallet.Delivered, delivered.State)
	f.grants.err = errLost
	pending, err := f.Spend(ctx, buy())
	require.NoError(t, err)
	require.Equal(t, wallet.Processing, pending.State)
	f.balance(t, 100)
	flag, err := orders.ParseTarget("", "pl")
	require.NoError(t, err)
	same := []orders.Target{flag, target}
	blocked, err := f.store.Pending(ctx, f.buyer, same)
	require.NoError(t, err)
	require.True(t, blocked)
	other := buy()
	other.Target = flag
	f.grants.alias = target
	_, err = f.Spend(ctx, other)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	rejected := f.clock.Now()
	require.ErrorIs(t, f.Reject(ctx, submission, rejected), errLost)
	f.balance(t, 100)
	f.grants.err = nil
	require.NoError(t, f.restart().Reject(ctx, submission, rejected))
	require.Len(t, f.grants.revoked, 3)
	require.ElementsMatch(t, []wallet.Delivery{delivered.Delivery(), pending.Delivery()}, f.grants.revoked[1:])
	f.balance(t, 350)
	blocked, err = f.store.Pending(ctx, f.buyer, same)
	require.NoError(t, err)
	require.False(t, blocked)
	for _, r := range []wallet.Receipt{delivered, pending} {
		got, err := f.Receipt(ctx, f.buyer, r.RequestID)
		require.NoError(t, err)
		require.Equal(t, wallet.Refunded, got.State)
	}
	f.clock.Advance(time.Millisecond)
	appeal, err := f.Spend(ctx, buy())
	require.NoError(t, err)
	require.Equal(t, wallet.Delivered, appeal.State)
	require.NoError(t, f.Reject(ctx, submission, rejected))
	f.balance(t, 225)
	require.Len(t, f.grants.revoked, 3)
}

func TestRejectionDuringPreflightPreventsALateGrant(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	f.fund(t, 350)
	in := f.purchase("flag.week", 125)
	var err error
	in.Target, err = orders.ParseTarget(uuid.NewString(), "")
	require.NoError(t, err)
	f.grants.preflight = func() {
		f.clock.Advance(time.Microsecond)
		require.NoError(t, f.restart().Reject(ctx, in.Target.Submission(), f.clock.Now()))
	}
	_, err = f.Spend(ctx, in)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	f.balance(t, 350)
	require.Empty(t, f.grants.attempts)
}

func TestRecoveryRevokesDeliveredTimeAfterTheSubscriberStopsRetrying(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	f.fund(t, 350)
	in := f.purchase("flag.week", 125)
	var err error
	in.Target, err = orders.ParseTarget(uuid.NewString(), "")
	require.NoError(t, err)
	r, err := f.Spend(ctx, in)
	require.NoError(t, err)
	require.Equal(t, wallet.Delivered, r.State)
	f.grants.err = errLost
	require.ErrorIs(t, f.Reject(ctx, in.Target.Submission(), f.clock.Now()), errLost)
	// A stale grant or refusal can finish after the rejection. Neither
	// settles the debit ahead of a successful cancellation.
	for _, stale := range []wallet.State{wallet.Delivered, wallet.Refunded} {
		require.NoError(t, f.store.Finish(ctx, r.Delivery(), stale, f.clock.Now()))
	}
	revoking, err := f.Receipt(ctx, f.buyer, in.RequestID)
	require.NoError(t, err)
	require.True(t, revoking.Revoking)
	f.balance(t, 225)
	f.clock.Advance(time.Minute)
	require.ErrorIs(t, f.restart().Recover(ctx), errLost)
	f.grants.err = nil
	f.clock.Advance(3 * time.Minute)
	require.NoError(t, f.restart().Recover(ctx))
	f.balance(t, 350)
	require.Len(t, f.grants.attempts, 1)
	require.Len(t, f.grants.revoked, 3)
	require.NoError(t, f.store.Finish(ctx, r.Delivery(), wallet.Delivered, f.clock.Now()))
	got, err := f.Receipt(ctx, f.buyer, in.RequestID)
	require.NoError(t, err)
	require.Equal(t, wallet.Refunded, got.State)
	require.False(t, got.Revoking)
	f.clock.Advance(3 * time.Minute)
	require.NoError(t, f.restart().Recover(ctx))
	f.balance(t, 350)
	require.Len(t, f.grants.revoked, 3)
}
