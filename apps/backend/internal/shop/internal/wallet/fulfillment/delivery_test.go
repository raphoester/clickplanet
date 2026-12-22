package fulfillment_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_payables"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet/fulfillment"
)

const (
	submission = "00000000-0000-0000-0000-000000000022"
	spend      = "00000000-0000-0000-0000-000000000033"
)

var (
	buyer = orders.AccountID{15: 1}
	when  = time.Date(2026, 12, 12, 9, 0, 0, 81234000, time.UTC)
)

func purchase(t *testing.T, sku string) wallet.Delivery {
	t.Helper()
	d := wallet.Delivery{ID: spend, Buyer: buyer, SKU: sku, AgreedAt: when}
	if sku != "freeze" {
		target, err := orders.ParseTarget(submission, "")
		require.NoError(t, err)
		d.Target = target
	}
	return d
}

type keeper struct {
	asked []proto.Message
	kept  uint32
	err   error
}

func (k *keeper) GetStreakRepair(_ context.Context, req *connect.Request[progressionv1.InternalGetStreakRepairRequest]) (*connect.Response[progressionv1.InternalGetStreakRepairResponse], error) {
	k.asked = append(k.asked, req.Msg)
	return connect.NewResponse(&progressionv1.InternalGetStreakRepairResponse{LostOn: "2026-12-12", Days: 37}), k.err
}

func (k *keeper) RepairStreak(_ context.Context, req *connect.Request[progressionv1.InternalRepairStreakRequest]) (*connect.Response[progressionv1.InternalRepairStreakResponse], error) {
	k.asked = append(k.asked, req.Msg)
	return connect.NewResponse(&progressionv1.InternalRepairStreakResponse{Repaired: k.kept == 1}), k.err
}

func TestRepairRetriesTheOriginalLossAndDeadline(t *testing.T) {
	rpc := &keeper{}
	f := fulfillment.New(nil, nil, rpc)
	loss, err := f.BrokenStreak(t.Context(), buyer)
	require.NoError(t, err)
	require.Equal(t, wallet.BrokenStreak{LostOn: "2026-12-12", Days: 37}, loss)
	require.Equal(t, buyer.String(), rpc.asked[0].(*progressionv1.InternalGetStreakRepairRequest).GetAccountId())
	item := wallet.Delivery{
		ID: spend, Buyer: buyer, SKU: wallet.RepairSKU, AgreedAt: when,
		RepairDay: loss.LostOn, RepairExpiresAt: when.Add(time.Hour),
	}
	_, release, err := f.Preflight(t.Context(), item)
	require.NoError(t, err)
	release()
	rpc.err = context.DeadlineExceeded
	refused, err := f.Deliver(t.Context(), item)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.False(t, refused)
	rpc.err, rpc.kept = nil, 1
	refused, err = f.Deliver(t.Context(), item)
	require.NoError(t, err)
	require.False(t, refused)
	for _, asked := range rpc.asked[1:] {
		require.True(t, proto.Equal(asked, &progressionv1.InternalRepairStreakRequest{
			AccountId: buyer.String(), GrantId: "shekels:" + spend, LostOn: loss.LostOn,
			AgreedAt: timestamppb.New(when), ExpiresAt: timestamppb.New(item.RepairExpiresAt),
		}))
	}
	rpc.kept = 0
	refused, err = f.Deliver(t.Context(), item)
	require.NoError(t, err)
	require.True(t, refused)
}

func (k *keeper) GrantTime(_ context.Context, req *connect.Request[flagsv1.GrantTimeRequest]) (*connect.Response[flagsv1.GrantTimeResponse], error) {
	k.asked = append(k.asked, req.Msg)
	return connect.NewResponse(&flagsv1.GrantTimeResponse{}), k.err
}

func (k *keeper) TakeBackTime(_ context.Context, req *connect.Request[flagsv1.TakeBackTimeRequest]) (*connect.Response[flagsv1.TakeBackTimeResponse], error) {
	k.asked = append(k.asked, req.Msg)
	return connect.NewResponse(&flagsv1.TakeBackTimeResponse{}), k.err
}

func (k *keeper) GrantFreezes(_ context.Context, req *connect.Request[progressionv1.InternalGrantFreezesRequest]) (*connect.Response[progressionv1.InternalGrantFreezesResponse], error) {
	k.asked = append(k.asked, req.Msg)
	return connect.NewResponse(&progressionv1.InternalGrantFreezesResponse{Kept: k.kept}), k.err
}

func TestAFlagSpendReplaysTheExactPaidOrderAndRevokesOnlyThatGrant(t *testing.T) {
	for sku, period := range map[string]flagsv1.TimePeriod{
		"flag.week":  flagsv1.TimePeriod_TIME_PERIOD_WEEK,
		"flag.month": flagsv1.TimePeriod_TIME_PERIOD_MONTH,
		"flag.year":  flagsv1.TimePeriod_TIME_PERIOD_YEAR,
	} {
		item := purchase(t, sku)
		flags := &keeper{err: context.DeadlineExceeded}
		f := fulfillment.New(nil, flags, nil)
		_, err := f.Deliver(t.Context(), item)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		flags.err = nil
		refused, err := f.Deliver(t.Context(), item)
		require.NoError(t, err)
		assert.False(t, refused)
		require.NoError(t, f.TakeBack(t.Context(), item))
		require.Len(t, flags.asked, 3)
		expected := &flagsv1.GrantTimeRequest{
			GrantId: "shekels:" + spend, Period: period, AccountId: buyer.String(),
			PaidAt: timestamppb.New(when), OrderedAt: timestamppb.New(when),
			Target: &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_SubmissionId{SubmissionId: submission}},
		}
		for _, got := range flags.asked[:2] {
			assert.True(t, proto.Equal(expected, got), "%v", got)
		}
		assert.True(t, proto.Equal(&flagsv1.TakeBackTimeRequest{GrantId: expected.GetGrantId()}, flags.asked[2]))
	}
}

func TestOneFreezeUsesOnlyItsOwnGrantAndAFullStockIsRefused(t *testing.T) {
	item := purchase(t, "freeze")
	for _, kept := range []uint32{0, 1, 2} {
		player := &keeper{kept: kept}
		f := fulfillment.New(nil, nil, player)
		aliases, release, err := f.Preflight(t.Context(), item)
		require.NoError(t, err)
		release()
		assert.Empty(t, aliases)
		refused, err := f.Deliver(t.Context(), item)
		if kept > 1 {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
		}
		assert.Equal(t, kept == 0, refused)
		require.Len(t, player.asked, 1)
		assert.True(t, proto.Equal(&progressionv1.InternalGrantFreezesRequest{
			AccountId: buyer.String(), GrantId: "shekels:" + spend, Freezes: 1,
		}, player.asked[0]))
		require.ErrorIs(t, f.TakeBack(t.Context(), item), wallet.ErrInvalid)
	}
}

func TestOnlyPermanentRefusalsRestoreTheBalance(t *testing.T) {
	for _, sku := range []string{"freeze", "flag.month"} {
		item := purchase(t, sku)
		for _, code := range []connect.Code{connect.CodeInvalidArgument, connect.CodeFailedPrecondition, connect.CodeUnavailable, connect.CodeInternal} {
			rpc := &keeper{err: connect.NewError(code, errors.New("grant failed"))}
			f := fulfillment.New(nil, rpc, rpc)
			refused, err := f.Deliver(t.Context(), item)
			if code == connect.CodeInvalidArgument || code == connect.CodeFailedPrecondition {
				assert.True(t, refused)
				require.NoError(t, err)
			} else {
				assert.False(t, refused)
				require.ErrorIs(t, err, rpc.err)
			}
			if sku != "freeze" {
				require.ErrorIs(t, f.TakeBack(t.Context(), item), rpc.err, "never acknowledge an unconfirmed revocation")
			}
		}
	}
}

type checkout struct{ err error }

func (c checkout) HoldForSpend(context.Context, orders.AccountID, orders.Target) ([]orders.Target, func(), error) {
	return nil, nil, c.err
}

func TestOnlyTheBuyerWhoseFlagCanBePurchasedCanProceed(t *testing.T) {
	item := purchase(t, "flag.year")
	for _, refusal := range []error{
		rpc_payables.ErrNotPayable, rpc_payables.ErrUnknown, rpc_payables.ErrNotYours,
		create_checkout_usecase.ErrChoosing, &create_checkout_usecase.InProgress{}, renewals.ErrRenewing,
	} {
		_, _, err := fulfillment.New(checkout{err: refusal}, nil, nil).Preflight(t.Context(), item)
		require.ErrorIs(t, err, wallet.ErrUnavailable)
	}
	_, _, err := fulfillment.New(checkout{err: context.DeadlineExceeded}, nil, nil).Preflight(t.Context(), item)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	for _, sku := range []string{"freeze", "flag.forever", "bonus"} {
		item.SKU = sku
		_, _, err := fulfillment.New(nil, nil, nil).Preflight(t.Context(), item)
		require.ErrorIs(t, err, wallet.ErrInvalid)
	}
}

type restoration struct {
	submission string
	rejected   time.Time
	err        error
}

func (r *restoration) Reject(_ context.Context, id string, at time.Time) error {
	r.submission, r.rejected = id, at
	return r.err
}

func TestRejectionPreservesTheCutoffAndIsAcknowledgedOnlyAfterRestoration(t *testing.T) {
	r := &restoration{err: context.DeadlineExceeded}
	heard := fulfillment.Rejected(r)
	event := &flagsv1.SubmissionRejected{SubmissionId: submission}
	require.Error(t, heard.Handle(t.Context(), event))
	assert.Empty(t, r.submission)
	event.RejectedAt = timestamppb.New(when)
	require.ErrorIs(t, heard.Handle(t.Context(), event), context.DeadlineExceeded)
	assert.Equal(t, submission, r.submission)
	assert.Equal(t, when, r.rejected)
	r.err = nil
	require.NoError(t, heard.Handle(t.Context(), event))
}
