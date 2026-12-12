package rpc_paid_time

import (
	"context"
	"fmt"
	"time"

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
	return p.GrantOrder(ctx, grantOf(taken.ID), taken.Order, taken.At)
}

// GrantOrder sends a paid period under the funding source's own grant ID. Only a Stripe
// payment has a Stripe receipt. Flags treats each source's paid time the same way.
func (p PaidTime) GrantOrder(ctx context.Context, grant string, order orders.Snapshot, at time.Time) error {
	target := &flagsv1.TimeTarget{}
	if kind, id := order.Target.Kept(); kind == orders.SubmissionTarget {
		target.Target = &flagsv1.TimeTarget_SubmissionId{SubmissionId: id}
	} else {
		target.Target = &flagsv1.TimeTarget_Flag{Flag: id}
	}
	_, err := p.flags.GrantTime(ctx, connect.NewRequest(&flagsv1.GrantTimeRequest{
		GrantId: grant, Target: target, Period: periodOf(order.Plan),
		PaidAt: timestamppb.New(at), AccountId: order.Buyer.String(),
		OrderedAt: timestamppb.New(order.AgreedAt),
	}))
	if refused(err) {
		return fmt.Errorf("%w: %w", payments.ErrRefused, err)
	}
	if err != nil {
		return fmt.Errorf("the flags module did not grant the time of %s: %w", grant, err)
	}
	return nil
}

func (p PaidTime) TakeBack(ctx context.Context, id payments.PaymentID) error {
	return p.Revoke(ctx, grantOf(id))
}

func (p PaidTime) Revoke(ctx context.Context, grant string) error {
	_, err := p.flags.TakeBackTime(ctx, connect.NewRequest(&flagsv1.TakeBackTimeRequest{GrantId: grant}))
	if refused(err) {
		return fmt.Errorf("%w: %w", payments.ErrRefused, err)
	}
	if err != nil {
		return fmt.Errorf("the flags module did not take back the time of %s: %w", grant, err)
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
