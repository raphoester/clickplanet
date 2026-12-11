package rpc_paid_time_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_paid_time"
)

var paidAt = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

type flags struct {
	asked []proto.Message
	err   error
}

func (f *flags) GrantTime(
	_ context.Context, req *connect.Request[flagsv1.GrantTimeRequest],
) (*connect.Response[flagsv1.GrantTimeResponse], error) {
	f.asked = append(f.asked, req.Msg)
	return connect.NewResponse(&flagsv1.GrantTimeResponse{}), f.err
}

func (f *flags) TakeBackTime(
	_ context.Context, req *connect.Request[flagsv1.TakeBackTimeRequest],
) (*connect.Response[flagsv1.TakeBackTimeResponse], error) {
	f.asked = append(f.asked, req.Msg)
	return connect.NewResponse(&flagsv1.TakeBackTimeResponse{}), f.err
}

func taken(t *testing.T, flag string) payments.Taken {
	t.Helper()
	target, err := orders.ParseTarget("", flag)
	require.NoError(t, err)
	return payments.Taken{
		ID: "in_1", At: paidAt,
		Order: orders.Snapshot{
			Buyer: orders.AccountID{15: 1}, Plan: plans.Year, Target: target, AgreedAt: paidAt.Add(-time.Minute),
		},
	}
}

func TestAPaymentsTimeIsAskedUnderItsGrantID(t *testing.T) {
	asked := &flags{}

	require.NoError(t, rpc_paid_time.New(asked).Grant(t.Context(), taken(t, "r-0000000001")))
	require.NoError(t, rpc_paid_time.New(asked).TakeBack(t.Context(), "in_1"))

	require.Len(t, asked.asked, 2)
	assert.True(t, proto.Equal(&flagsv1.GrantTimeRequest{
		GrantId: "stripe:in_1", Target: &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_Flag{Flag: "r-0000000001"}},
		Period: flagsv1.TimePeriod_TIME_PERIOD_YEAR, PaidAt: timestamppb.New(paidAt),
		AccountId: "00000000-0000-0000-0000-000000000001", OrderedAt: timestamppb.New(paidAt.Add(-time.Minute)),
	}, asked.asked[0]), "%v", asked.asked[0])
	assert.True(t, proto.Equal(&flagsv1.TakeBackTimeRequest{GrantId: "stripe:in_1"}, asked.asked[1]),
		"%v", asked.asked[1])
}

func TestARefusalForGoodIsTold(t *testing.T) {
	for _, code := range []connect.Code{connect.CodeFailedPrecondition, connect.CodeInvalidArgument} {
		paidTime := rpc_paid_time.New(&flags{err: connect.NewError(code, errors.New("no"))})

		require.ErrorIs(t, paidTime.Grant(t.Context(), taken(t, "r-0000000001")), payments.ErrRefused, code)
		require.ErrorIs(t, paidTime.TakeBack(t.Context(), "in_1"), payments.ErrRefused, code)
	}
}

func TestAnyOtherErrorIsNoAnswer(t *testing.T) {
	paidTime := rpc_paid_time.New(&flags{err: connect.NewError(connect.CodeUnavailable, errors.New("down"))})

	err := paidTime.Grant(t.Context(), taken(t, "r-0000000001"))
	require.Error(t, err)
	assert.NotErrorIs(t, err, payments.ErrRefused)
	err = paidTime.TakeBack(t.Context(), "in_1")
	require.Error(t, err)
	assert.NotErrorIs(t, err, payments.ErrRefused)
}
