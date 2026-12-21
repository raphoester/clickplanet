package removed_subscriber_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/usecases/stop_sales_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals/usecases/hear_renewal_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/removed_subscriber"
)

type provider struct {
	expired   *cpcolls.Set[checkouts.SessionID]
	cancelled *cpcolls.Set[renewals.SubscriptionID]
	failure   error
}

func (p provider) Expire(_ context.Context, id checkouts.SessionID) error {
	p.expired.Add(id)
	return nil
}

func (p provider) Cancel(_ context.Context, id renewals.SubscriptionID) error {
	if p.failure != nil {
		return p.failure
	}
	p.cancelled.Add(id)
	return nil
}

func TestRemovalStopsBothTargetsAndLateNoticesButLeavesLaterPurchasesAlone(t *testing.T) {
	ctx := t.Context()
	at := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	pages, subs := checkouts.NewMemoryStore(), renewals.NewMemoryStore()
	gate := &provider{expired: cpcolls.NewSet[checkouts.SessionID](), cancelled: cpcolls.NewSet[renewals.SubscriptionID](), failure: errors.New("offline")}
	sub := removed_subscriber.Subscriber{Removals: pages, Stop: stop_sales_usecase.UseCase{
		Clock: cptime.NewFixedClock(at.Add(time.Hour)), Pages: pages, Renewals: subs, Gateway: gate,
	}}
	flag, err := orders.ParseTarget("", "r-0000000001")
	require.NoError(t, err)
	first := renewals.TestRenewing("sub_first", orders.AccountID{15: 1}, at.AddDate(0, 1, 0), at)
	added, later := first, first
	added.ID, added.Order.Target = "sub_added", flag
	later.ID, later.Order.Target, later.Order.AgreedAt = "sub_later", flag, at.Add(time.Minute)
	subs.Seed(first, added, later)
	for _, row := range []renewals.Snapshot{first, added, later} {
		page := checkouts.Page{Session: checkouts.SessionID("cs_" + row.ID.String())}
		require.NoError(t, pages.Save(ctx, checkouts.Legacy(page, row.Order.Target, "", row.Order.AgreedAt)))
	}
	event := &flagsv1.FlagRemoved{Flag: flag.Flag(), SubmissionIds: []string{first.Order.Target.Submission()}, RemovedAt: timestamppb.New(at)}
	require.ErrorIs(t, sub.Handle(ctx, event), gate.failure)
	require.Equal(t, cpcolls.NewSet[checkouts.SessionID]("cs_sub_first", "cs_sub_added"), gate.expired)
	gate.failure = nil
	for range 2 {
		require.NoError(t, sub.Handle(ctx, event))
	}
	require.Equal(t, cpcolls.NewSet(first.ID, added.ID), gate.cancelled)
	hear := hear_renewal_usecase.New(cpatomic.FakeTransactioner{}, notices.NewMemoryInbox(), subs, pages, gate)
	late := hear_renewal_usecase.In{Event: "evt_late", Told: renewals.Told{
		ID: "sub_late", Order: first.Order, State: renewals.Renewing, PeriodEndsAt: first.PeriodEndsAt, At: at.Add(time.Minute),
	}}
	gate.failure = errors.New("offline")
	require.ErrorIs(t, hear.Execute(ctx, late), gate.failure)
	gate.failure = nil
	require.NoError(t, hear.Execute(ctx, late))
	require.True(t, gate.cancelled.Contains(late.Told.ID))
}
