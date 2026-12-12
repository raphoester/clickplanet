package create_checkout_usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_payables"
)

type stalledPage struct {
	*pages
	started, finish chan struct{}
}

func (p stalledPage) Checkout(ctx context.Context, order orders.Order, offer plans.Offer) (checkouts.Page, error) {
	close(p.started)
	<-p.finish
	return p.pages.Checkout(ctx, order, offer)
}

func credit(t *testing.T) create_checkout_usecase.Credit {
	t.Helper()
	return create_checkout_usecase.Credit{Account: buyer.String(), Linked: true, ID: "coins:1", Target: target(t)}
}

func TestCheckoutExcludesCreditsDuringCreationAndUntilConfirmedExpiry(t *testing.T) {
	sold := stalledPage{&pages{}, make(chan struct{}), make(chan struct{})}
	uses := 0
	flag, err := orders.ParseTarget("", "xb")
	require.NoError(t, err)
	flags := payables{others: []orders.Target{target(t), flag}, spend: func(context.Context, orders.AccountID, orders.Target, string) error {
		uses++
		return nil
	}}
	kept := stores(renewals.NewMemoryStore())
	shop := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), flags, kept, sold)
	cash := in(t, "week")
	done := make(chan error, 1)
	go func() {
		_, err := shop.Execute(t.Context(), cash)
		done <- err
	}()
	<-sold.started
	use := credit(t)
	assert.ErrorIs(t, shop.UseCredit(t.Context(), use), create_checkout_usecase.ErrChoosing)
	use.Target = flag
	assert.ErrorIs(t, shop.UseCredit(t.Context(), use), create_checkout_usecase.ErrChoosing, "also by the opened flag")
	close(sold.finish)
	require.NoError(t, <-done)

	// Start again with only the persisted checkout. An unpaid page and a completed page waiting for its webhook
	// both protect the buyer, even when the name of the target changed.
	shop = create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), flags, kept, sold)
	for _, state := range []checkouts.Live{{URL: "open"}, {}} {
		sold.current = &state
		var pending *create_checkout_usecase.InProgress
		require.ErrorAs(t, shop.UseCredit(t.Context(), use), &pending)
		assert.Equal(t, sold.refs[0], pending.ID)
	}
	sold.fail = context.DeadlineExceeded
	require.ErrorIs(t, shop.UseCredit(t.Context(), use), context.DeadlineExceeded)
	assert.Zero(t, uses, "an ambiguous provider reply cannot release a published page")
	assert.Zero(t, sold.closureCount)
	sold.fail = nil
	sold.current = &checkouts.Live{Expired: true}
	require.NoError(t, shop.UseCredit(t.Context(), use))
	assert.Equal(t, 1, uses)
}

func TestAnInFlightCreditExcludesCashEvenWhenTheTabLeaves(t *testing.T) {
	for _, outcome := range []error{nil, rpc_payables.ErrNotPayable, context.DeadlineExceeded} {
		started, finish := make(chan struct{}), make(chan struct{})
		use := credit(t)
		flag, err := orders.ParseTarget("", "xb")
		require.NoError(t, err)
		flags := payables{others: []orders.Target{use.Target}, spend: func(ctx context.Context, by orders.AccountID, to orders.Target, id string) error {
			assert.Equal(t, buyer, by)
			assert.Equal(t, use.Target, to)
			assert.Equal(t, use.ID, id)
			close(started)
			<-finish
			assert.NoError(t, ctx.Err())
			return outcome
		}}
		sold := &pages{}
		shop := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), flags, stores(renewals.NewMemoryStore()), sold)
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error, 1)
		go func() { done <- shop.UseCredit(ctx, use) }()
		<-started
		cancel()
		for _, name := range []orders.Target{use.Target, flag} {
			cash := in(t, "week")
			cash.Target = name
			_, err := shop.Execute(t.Context(), cash)
			assert.ErrorIs(t, err, create_checkout_usecase.ErrChoosing)
		}
		assert.Empty(t, sold.refs)
		close(finish)
		require.ErrorIs(t, <-done, outcome)
		_, err = shop.Execute(t.Context(), in(t, "week"))
		require.NoError(t, err, "a later explicit purchase can extend time")
		assert.Len(t, sold.refs, 1)
	}
}

func TestAProviderTimeoutDoesNotStrandACreditOrLetALatePageBind(t *testing.T) {
	kept := stores(renewals.NewMemoryStore())
	sold := &pages{fail: context.DeadlineExceeded}
	uses := 0
	flags := payables{spend: func(context.Context, orders.AccountID, orders.Target, string) error {
		uses++
		return nil
	}}
	shop := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), flags, kept, sold)
	_, err := shop.Execute(t.Context(), in(t, "month"))
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.NoError(t, shop.UseCredit(t.Context(), credit(t)))
	require.Error(t, kept.Checkouts.Bind(t.Context(), sold.refs[0], "cs_late"))
	assert.Equal(t, 1, uses)
}

func TestCreditIsIndependentOfTheCatalogAndOtherBuyersAndFlags(t *testing.T) {
	kept := stores(renewals.NewMemoryStore())
	uses := 0
	flags := payables{spend: func(context.Context, orders.AccountID, orders.Target, string) error {
		uses++
		return nil
	}}
	sold := &pages{}
	shop := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), flags, kept, sold)
	_, err := shop.Execute(t.Context(), in(t, "week"))
	require.NoError(t, err)
	off := create_checkout_usecase.New(cptime.NewFixedClock(now), plans.Catalog{}, flags, kept, sold)
	use := credit(t)
	use.Account = orders.AccountID{15: 2}.String()
	require.NoError(t, off.UseCredit(t.Context(), use))
	use = credit(t)
	use.Target, err = orders.ParseTarget("", "xb")
	require.NoError(t, err)
	require.NoError(t, off.UseCredit(t.Context(), use))
	use.Linked = false
	require.ErrorIs(t, off.UseCredit(t.Context(), use), orders.ErrGuest)
	assert.Equal(t, 2, uses)
}
