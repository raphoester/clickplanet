package postgres_wallet_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func atLastMinute(t *testing.T) (fixture, time.Time) {
	t.Helper()
	f := setup(t)
	midnight := f.clock.Now().Truncate(24 * time.Hour).Add(24 * time.Hour)
	f.clock.Advance(midnight.Sub(f.clock.Now()) - time.Minute)
	f.grants.loss = wallet.BrokenStreak{LostOn: f.clock.Now().Format(time.DateOnly), Days: 37}
	return f, midnight
}

func TestRepairAfterDelayedCreditSurvivesRestartAndLostResponse(t *testing.T) {
	f, midnight := atLastMinute(t)
	ctx := t.Context()
	start := f.checkout(t, 15)
	start.SKU, start.RepairDay = wallet.RepairSKU, f.grants.loss.LostOn
	before, err := f.StreakRepair(ctx, f.buyer)
	require.NoError(t, err)
	require.True(t, before.ExpiresAt.Equal(midnight))
	page, err := f.Create(ctx, start)
	require.NoError(t, err)
	require.NotEmpty(t, page.URL)
	f.gateway.result = f.paid()
	f.clock.Advance(10 * time.Minute)
	waiting, err := f.StreakRepair(ctx, f.buyer)
	require.NoError(t, err)
	require.Empty(t, waiting, "a checkout or redirect proves nothing")
	credit := f.clock.Now()
	paid, err := f.restart().Order(ctx, f.buyer, page.Order.ID)
	require.NoError(t, err)
	require.Equal(t, start.RepairDay, paid.RepairDay)
	f.balance(t, 15)
	require.Empty(t, f.grants.attempts, "a top-up alone never buys a repair")
	offer, err := f.restart().StreakRepair(ctx, f.buyer)
	require.NoError(t, err)
	require.True(t, offer.ExpiresAt.Equal(credit.Add(30*time.Minute)))
	require.Equal(t, f.grants.loss, offer.BrokenStreak)
	other, err := f.StreakRepair(ctx, orders.AccountID(uuid.New()))
	require.NoError(t, err)
	require.Empty(t, other, "the credit belongs to the buyer")
	f.clock.Advance(29 * time.Minute)
	require.NoError(t, f.Confirm(ctx, wallet.Notice{Order: paid.ID, Session: paid.Session}))
	again, err := f.StreakRepair(ctx, f.buyer)
	require.NoError(t, err)
	require.Equal(t, offer, again, "a repeated webhook cannot reset the countdown")
	in := f.purchase(wallet.RepairSKU, 15)
	in.RepairDay = start.RepairDay
	f.grants.err = errLost
	r, err := f.Spend(ctx, in)
	require.NoError(t, err)
	require.Equal(t, wallet.Processing, r.State)
	f.balance(t, 0)
	f.grants.err = nil
	f.grants.loss = wallet.BrokenStreak{}
	f.clock.Advance(2 * time.Hour)
	require.NoError(t, f.restart().Recover(ctx))
	require.Len(t, f.grants.attempts, 2)
	for _, d := range f.grants.attempts {
		require.Equal(t, r.ID, d.ID)
		require.Equal(t, in.RepairDay, d.RepairDay)
		require.True(t, d.AgreedAt.Equal(r.AgreedAt))
		require.True(t, d.RepairExpiresAt.Equal(offer.ExpiresAt))
	}
	replay, err := f.Spend(ctx, in)
	require.NoError(t, err)
	require.Equal(t, wallet.Delivered, replay.State)
	require.Equal(t, in.RepairDay, replay.RepairDay)
	in.RepairDay = "2024-01-01"
	_, err = f.Spend(ctx, in)
	require.ErrorIs(t, err, wallet.ErrMismatch)
	reopened, err := f.Create(ctx, start)
	require.NoError(t, err)
	require.Equal(t, wallet.Paid, reopened.Order.State)
	f.balance(t, 0)
}

func TestRepairDeadlineIsExclusiveAndRequiresAQualifyingCredit(t *testing.T) {
	f, midnight := atLastMinute(t)
	ctx := t.Context()
	f.fund(t, 50)
	offer, err := f.StreakRepair(ctx, f.buyer)
	require.NoError(t, err)
	require.True(t, offer.ExpiresAt.Equal(midnight.Add(29*time.Minute)))
	f.clock.Advance(time.Minute)
	f.fund(t, 125)
	f.clock.Advance(29 * time.Minute)
	expired, err := f.StreakRepair(ctx, f.buyer)
	require.NoError(t, err)
	require.Empty(t, expired, "a pack started after midnight cannot chain an extension")
	in := f.purchase(wallet.RepairSKU, 15)
	in.RepairDay = offer.LostOn
	_, err = f.Spend(ctx, in)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	f.balance(t, 175)
}

func TestProcessingRepairPreventsAnotherTargetedTopUp(t *testing.T) {
	f, _ := atLastMinute(t)
	ctx := t.Context()
	start := f.checkout(t, 15)
	start.SKU, start.RepairDay = wallet.RepairSKU, f.grants.loss.LostOn
	page, err := f.Create(ctx, start)
	require.NoError(t, err)
	f.gateway.result = f.paid()
	_, err = f.Order(ctx, f.buyer, page.Order.ID)
	require.NoError(t, err)
	in := f.purchase(wallet.RepairSKU, 15)
	in.RepairDay = start.RepairDay
	f.grants.err = errLost
	receipt, err := f.Spend(ctx, in)
	require.NoError(t, err)
	require.Equal(t, wallet.Processing, receipt.State)
	f.balance(t, 0)
	other := f.restart()
	offer, err := other.StreakRepair(ctx, f.buyer)
	require.NoError(t, err)
	require.Empty(t, offer)
	replay, err := other.Create(ctx, start)
	require.NoError(t, err)
	require.Equal(t, wallet.Paid, replay.Order.State)
	start.RequestID = uuid.NewString()
	_, err = other.Create(ctx, start)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
}

func TestRepairCheckoutRechecksLossAcrossMidnightBeforeSharingTheURL(t *testing.T) {
	for _, restored := range []bool{false, true} {
		f, _ := atLastMinute(t)
		start := f.checkout(t, 15)
		start.SKU, start.RepairDay = wallet.RepairSKU, f.grants.loss.LostOn
		f.gateway.onOpen = func(wallet.TopUp) {
			f.clock.Advance(2 * time.Minute)
			if restored {
				f.grants.loss = wallet.BrokenStreak{}
			}
		}
		page, err := f.Create(t.Context(), start)
		if restored {
			require.ErrorIs(t, err, wallet.ErrUnavailable)
			require.Empty(t, page.URL)
		} else {
			require.NoError(t, err)
			require.NotEmpty(t, page.URL, "the reservation was made in time")
		}
	}
}

func TestARepairCannotTargetAnotherDayOrChargeTwice(t *testing.T) {
	f, _ := atLastMinute(t)
	ctx := t.Context()
	start := f.checkout(t, 15)
	start.SKU, start.RepairDay = wallet.RepairSKU, "1999-01-01"
	_, err := f.Create(ctx, start)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	f.fund(t, 50)
	in := f.purchase(wallet.RepairSKU, 15)
	_, err = f.Spend(ctx, in)
	require.ErrorIs(t, err, wallet.ErrInvalid)
	in.RepairDay = start.RepairDay
	_, err = f.Spend(ctx, in)
	require.ErrorIs(t, err, wallet.ErrUnavailable)
	in.RepairDay = f.grants.loss.LostOn
	f.grants.refused = true
	refund, err := f.Spend(ctx, in)
	require.NoError(t, err)
	require.Equal(t, wallet.Refunded, refund.State)
	f.balance(t, 50)
	f.grants.refused = false
	in.RequestID = uuid.NewString()
	r, err := f.Spend(ctx, in)
	require.NoError(t, err)
	require.Equal(t, wallet.Delivered, r.State)
	in.RequestID = uuid.NewString()
	_, err = f.Spend(ctx, in)
	require.ErrorIs(t, err, wallet.ErrUnavailable, "a concurrent second offer must not debit the buyer")
	f.balance(t, 35)
}
