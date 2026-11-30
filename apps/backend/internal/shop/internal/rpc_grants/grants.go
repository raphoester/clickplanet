package rpc_grants

import (
	"context"
	"errors"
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

func New(flags Flags) Grants {
	return Grants{flags: flags}
}

// Grants asks the flags module, in its words, for the time a payment bought and for it back, under the payment's
// grant id: asked again, it answers the same.
type Grants struct {
	flags Flags
}

// GrantTime is nil once the flags module granted or held the payment's time, or took it back before it heard of it;
// payments.Refusal, with its why, for a refusal for good (FailedPrecondition, InvalidArgument). Any other error is no
// answer.
func (g Grants) GrantTime(ctx context.Context, received payments.Received) error {
	order := received.Order
	target := &flagsv1.TimeTarget{}
	if kind, id := order.Target.Kept(); kind == orders.SubmissionTarget {
		target.Target = &flagsv1.TimeTarget_SubmissionId{SubmissionId: id}
	} else {
		target.Target = &flagsv1.TimeTarget_Flag{Flag: id}
	}
	asked := &flagsv1.GrantTimeRequest{
		GrantId: received.ID.GrantID(), Target: target, Period: periodOf(order.Plan),
		PaidAt: timestamppb.New(received.At), AccountId: order.Buyer.String(),
		OrderedAt: timestamppb.New(order.AgreedAt),
	}
	if !received.LastsUntil.IsZero() {
		asked.OpenAtLeastUntil = timestamppb.New(received.LastsUntil)
	}
	_, err := g.flags.GrantTime(ctx, connect.NewRequest(asked))
	switch connect.CodeOf(err) {
	case connect.CodeFailedPrecondition, connect.CodeInvalidArgument:
		return payments.Refusal{Why: messageOf(err)}
	}
	if err != nil {
		return fmt.Errorf("the flags module did not answer for the time of %s: %w", received.ID, err)
	}
	return nil
}

// TakeBackTime is nil once the flags module took back the payment's time, or kept it taken back before its grant.
func (g Grants) TakeBackTime(ctx context.Context, payment payments.PaymentID, at time.Time) error {
	if _, err := g.flags.TakeBackTime(ctx, connect.NewRequest(&flagsv1.TakeBackTimeRequest{
		GrantId: payment.GrantID(), DecidedAt: timestamppb.New(at),
	})); err != nil {
		return fmt.Errorf("the flags module did not take back the time of %s: %w", payment, err)
	}
	return nil
}

// The receiver's own words, without the code connect puts before them.
func messageOf(err error) string {
	var refused *connect.Error
	if errors.As(err, &refused) {
		return refused.Message()
	}
	return err.Error()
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
