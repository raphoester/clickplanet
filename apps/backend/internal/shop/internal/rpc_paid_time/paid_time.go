package rpc_paid_time

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

type Flags interface {
	GrantTime(
		ctx context.Context, req *connect.Request[flagsv1.GrantTimeRequest],
	) (*connect.Response[flagsv1.GrantTimeResponse], error)
	TakeBackTime(
		ctx context.Context, req *connect.Request[flagsv1.TakeBackTimeRequest],
	) (*connect.Response[flagsv1.TakeBackTimeResponse], error)
}

func New(flags Flags) PaidTime {
	return PaidTime{flags: flags}
}

// PaidTime asks the flags module, in its words, for the time each payment bought, under the payment's grant id.
type PaidTime struct {
	flags Flags
}

func (p PaidTime) Grant(ctx context.Context, taken payments.Taken) error {
	target := &flagsv1.TimeTarget{}
	if kind, id := taken.Order.Target.Kept(); kind == orders.SubmissionTarget {
		target.Target = &flagsv1.TimeTarget_SubmissionId{SubmissionId: id}
	} else {
		target.Target = &flagsv1.TimeTarget_Flag{Flag: id}
	}
	_, err := p.flags.GrantTime(ctx, connect.NewRequest(&flagsv1.GrantTimeRequest{
		GrantId: grantOf(taken.ID), Target: target, Period: periodOf(taken.Order.Plan),
		PaidAt: timestamppb.New(taken.At), AccountId: taken.Order.Buyer.String(),
		OrderedAt: timestamppb.New(taken.Order.AgreedAt),
	}))
	if refused(err) {
		return fmt.Errorf("%w: %w", payments.ErrRefused, err)
	}
	if err != nil {
		return fmt.Errorf("the flags module did not grant the time of %s: %w", taken.ID, err)
	}
	return nil
}

func (p PaidTime) TakeBack(ctx context.Context, id payments.PaymentID) error {
	_, err := p.flags.TakeBackTime(ctx, connect.NewRequest(&flagsv1.TakeBackTimeRequest{GrantId: grantOf(id)}))
	if refused(err) {
		return fmt.Errorf("%w: %w", payments.ErrRefused, err)
	}
	if err != nil {
		return fmt.Errorf("the flags module did not take back the time of %s: %w", id, err)
	}
	return nil
}

func grantOf(id payments.PaymentID) string {
	return "stripe:" + id.String()
}

func refused(err error) bool {
	switch connect.CodeOf(err) {
	case connect.CodeInvalidArgument, connect.CodeFailedPrecondition:
		return true
	}
	return false
}

func periodOf(plan plans.Plan) flagsv1.TimePeriod {
	switch plan {
	case plans.Week:
		return flagsv1.TimePeriod_TIME_PERIOD_WEEK
	case plans.Month:
		return flagsv1.TimePeriod_TIME_PERIOD_MONTH
	case plans.Year:
		return flagsv1.TimePeriod_TIME_PERIOD_YEAR
	}
	return flagsv1.TimePeriod_TIME_PERIOD_UNSPECIFIED
}
