package create_checkout_usecase_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

func TestASpendChecksEveryAliasForRunningRenewalsAndOlderOrders(t *testing.T) {
	opened, err := orders.ParseTarget("", "xb")
	require.NoError(t, err)
	subs, provider := renewals.NewMemoryStore(), &pages{}
	kept := stores(subs)
	legacy := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{}, kept, provider)
	page, err := legacy.Execute(t.Context(), in(t, "month"))
	require.NoError(t, err)

	shop := create_checkout_usecase.New(cptime.NewFixedClock(now), plans.Catalog{},
		payables{others: []orders.Target{target(t)}}, kept, provider)
	for _, live := range []checkouts.Live{{URL: "open"}, {}} {
		provider.current = &live
		_, _, err = shop.HoldForSpend(t.Context(), buyer, opened)
		var pending *create_checkout_usecase.InProgress
		require.ErrorAs(t, err, &pending)
		assert.Equal(t, page.ID, pending.ID)
	}
	provider.fail = context.DeadlineExceeded
	_, _, err = shop.HoldForSpend(t.Context(), buyer, opened)
	require.ErrorIs(t, err, context.DeadlineExceeded)

	provider.fail, provider.current = nil, &checkouts.Live{Expired: true}
	renewing := renewals.TestRenewing("sub_other", orders.AccountID{15: 2}, now.AddDate(0, 1, 0), now)
	subs.Seed(renewing)
	_, _, err = shop.HoldForSpend(t.Context(), buyer, opened)
	require.ErrorIs(t, err, renewals.ErrRenewing)

	renewing.State = renewals.Ended
	subs.Seed(renewing)
	same, release, err := shop.HoldForSpend(t.Context(), buyer, opened)
	require.NoError(t, err)
	defer release()
	assert.Equal(t, []orders.Target{opened, target(t)}, same)
	assert.Zero(t, provider.closureCount, "a spend never closes a live page")
}

type spending struct{ target orders.Target }

func (s *spending) Pending(_ context.Context, by orders.AccountID, same []orders.Target) (bool, error) {
	return buyer == by && slices.Contains(same, s.target), nil
}

func TestAnOutstandingSpendExcludesCreditAndCashAcrossARestart(t *testing.T) {
	opened, err := orders.ParseTarget("", "xb")
	require.NoError(t, err)
	used := 0
	aliases := payables{others: []orders.Target{target(t)}, spend: func(context.Context, orders.AccountID, orders.Target, string) error {
		used++
		return nil
	}}
	sold := &pages{}
	pending := &spending{}
	build := func() *create_checkout_usecase.UseCase {
		shop := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), aliases, stores(renewals.NewMemoryStore()), sold)
		shop.CheckPendingWith(pending)
		return shop
	}
	shop := build()
	_, release, err := shop.HoldForSpend(t.Context(), buyer, opened)
	require.NoError(t, err)
	check := func() {
		require.ErrorIs(t, shop.UseCredit(t.Context(), credit(t)), create_checkout_usecase.ErrChoosing)
		_, err := shop.Execute(t.Context(), in(t, "week"))
		require.ErrorIs(t, err, create_checkout_usecase.ErrChoosing)
		assert.Zero(t, used)
		assert.Empty(t, sold.orders)
	}
	check()
	pending.target = target(t)
	release()
	shop = build()
	check()
	pending.target = orders.Target{}
	require.NoError(t, shop.UseCredit(t.Context(), credit(t)))
	assert.Equal(t, 1, used)
}

func TestACreditExcludesASpendWhileFlagsDecides(t *testing.T) {
	var shop *create_checkout_usecase.UseCase
	aliases := payables{spend: func(ctx context.Context, by orders.AccountID, target orders.Target, _ string) error {
		_, _, err := shop.HoldForSpend(ctx, by, target)
		require.ErrorIs(t, err, create_checkout_usecase.ErrChoosing)
		return nil
	}}
	shop = create_checkout_usecase.New(cptime.NewFixedClock(now), plans.Catalog{}, aliases, stores(renewals.NewMemoryStore()), &pages{})
	require.NoError(t, shop.UseCredit(t.Context(), credit(t)))
}
