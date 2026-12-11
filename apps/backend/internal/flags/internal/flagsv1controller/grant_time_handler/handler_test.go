package grant_time_handler_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/grant_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

var (
	orderedAt = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	paidAt    = orderedAt.Add(time.Minute)
)

type answering struct {
	err  error
	paid []grants.Paid
}

func (a *answering) Execute(_ context.Context, paid grants.Paid) error {
	a.paid = append(a.paid, paid)
	return a.err
}

func valid() *flagsv1.GrantTimeRequest {
	return &flagsv1.GrantTimeRequest{
		GrantId: "stripe:cs_1", Target: &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_Flag{Flag: "r-0000000001"}},
		Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, PaidAt: timestamppb.New(paidAt),
		AccountId: "00000000-0000-0000-0000-000000000001", OrderedAt: timestamppb.New(orderedAt),
	}
}

func TestThePaymentsTimeIsGrantedUnderItsId(t *testing.T) {
	useCase := &answering{}
	_, err := grant_time_handler.New(useCase).GrantTime(t.Context(), connect.NewRequest(valid()))
	require.NoError(t, err)
	assert.Equal(t, []grants.Paid{{
		Grant: "stripe:cs_1", Target: grants.FlagTarget("r-0000000001"), Period: grants.Month,
		By: catalog.AccountID{15: 1}, OrderedAt: orderedAt, At: paidAt,
	}}, useCase.paid)
}

func TestWhatDoesNotReadIsInvalid(t *testing.T) {
	for name, change := range map[string]func(*flagsv1.GrantTimeRequest){
		"no id":         func(r *flagsv1.GrantTimeRequest) { r.GrantId = "" },
		"no target":     func(r *flagsv1.GrantTimeRequest) { r.Target = nil },
		"no period":     func(r *flagsv1.GrantTimeRequest) { r.Period = flagsv1.TimePeriod_TIME_PERIOD_UNSPECIFIED },
		"no account":    func(r *flagsv1.GrantTimeRequest) { r.AccountId = "" },
		"no order time": func(r *flagsv1.GrantTimeRequest) { r.OrderedAt = nil },
		"no paid time":  func(r *flagsv1.GrantTimeRequest) { r.PaidAt = nil },
	} {
		req := valid()
		change(req)
		useCase := &answering{}
		_, err := grant_time_handler.New(useCase).GrantTime(t.Context(), connect.NewRequest(req))
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), name)
		assert.Empty(t, useCase.paid, name)
	}
}

func TestAPaymentTheRulesRefuseFailsItsPrecondition(t *testing.T) {
	_, err := grant_time_handler.New(&answering{err: fmt.Errorf("wrapped: %w", grants.ErrRefused)}).
		GrantTime(t.Context(), connect.NewRequest(valid()))
	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
}
