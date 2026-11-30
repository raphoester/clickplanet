package rpc_grants_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_grants"
)

var paidAt = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)

type flags struct {
	answer    error
	granted   []*flagsv1.GrantTimeRequest
	takenBack []*flagsv1.TakeBackTimeRequest
}

func (f *flags) GrantTime(
	_ context.Context, req *connect.Request[flagsv1.GrantTimeRequest],
) (*connect.Response[flagsv1.GrantTimeResponse], error) {
	f.granted = append(f.granted, req.Msg)
	if f.answer != nil {
		return nil, f.answer
	}
	return connect.NewResponse(&flagsv1.GrantTimeResponse{}), nil
}

func (f *flags) TakeBackTime(
	_ context.Context, req *connect.Request[flagsv1.TakeBackTimeRequest],
) (*connect.Response[flagsv1.TakeBackTimeResponse], error) {
	f.takenBack = append(f.takenBack, req.Msg)
	if f.answer != nil {
		return nil, f.answer
	}
	return connect.NewResponse(&flagsv1.TakeBackTimeResponse{}), nil
}

func received(t *testing.T) payments.Received {
	t.Helper()
	target, err := orders.ParseTarget("", "r-0000000001")
	require.NoError(t, err)
	return payments.Received{
		ID: "in_1", At: paidAt, LastsUntil: paidAt.AddDate(0, 1, 1),
		Order: orders.Snapshot{
			Buyer: orders.AccountID{15: 1}, Plan: plans.Month, Target: target, AgreedAt: paidAt.Add(-time.Minute),
		},
	}
}

func TestAPaymentIsAskedInTheFlagsWordsUnderItsGrantID(t *testing.T) {
	asked := &flags{}

	require.NoError(t, rpc_grants.New(asked).GrantTime(t.Context(), received(t)))

	require.Len(t, asked.granted, 1)
	assert.True(t, proto.Equal(&flagsv1.GrantTimeRequest{
		GrantId: "stripe:in_1", Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, PaidAt: timestamppb.New(paidAt),
		Target:    &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_Flag{Flag: "r-0000000001"}},
		AccountId: orders.AccountID{15: 1}.String(), OrderedAt: timestamppb.New(paidAt.Add(-time.Minute)),
		OpenAtLeastUntil: timestamppb.New(paidAt.AddDate(0, 1, 1)),
	}, asked.granted[0]), "%v", asked.granted[0])
}

func TestARefusalForGoodIsTheShopsRefusalWithTheFlagsWhy(t *testing.T) {
	for _, code := range []connect.Code{connect.CodeFailedPrecondition, connect.CodeInvalidArgument} {
		err := rpc_grants.New(&flags{answer: connect.NewError(code, errors.New("the flag was removed"))}).
			GrantTime(t.Context(), received(t))

		var refusal payments.Refusal
		require.ErrorAs(t, err, &refusal, code.String())
		assert.Equal(t, "the flag was removed", refusal.Why)
	}
}

func TestAnyOtherErrorIsNoAnswer(t *testing.T) {
	err := rpc_grants.New(&flags{answer: connect.NewError(connect.CodeUnavailable, errors.New("down"))}).
		GrantTime(t.Context(), received(t))

	require.Error(t, err)
	var refusal payments.Refusal
	assert.NotErrorAs(t, err, &refusal)
}

func TestAPaymentTakenBackIsAskedUnderItsGrantID(t *testing.T) {
	asked := &flags{}

	require.NoError(t, rpc_grants.New(asked).TakeBackTime(t.Context(), "in_1", paidAt))

	require.Len(t, asked.takenBack, 1)
	assert.True(t, proto.Equal(&flagsv1.TakeBackTimeRequest{GrantId: "stripe:in_1", DecidedAt: timestamppb.New(paidAt)},
		asked.takenBack[0]))
}
