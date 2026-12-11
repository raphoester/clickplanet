package taken_subscriber

import (
	"context"
	"errors"
	"fmt"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers"
)

type UseCase interface {
	Execute(ctx context.Context, taken payments.Taken) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

// Subscriber asks the flags module for the time of each payment the shop took: acked once the flags module answered.
type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*shopv1.PaymentTaken] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *shopv1.PaymentTaken) error {
	taken, err := takenOf(event)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	err = s.useCase.Execute(ctx, taken)
	if errors.Is(err, payments.ErrRefused) {
		return nil
	}
	return err //nolint:wrapcheck // the use case named it.
}

func takenOf(event *shopv1.PaymentTaken) (payments.Taken, error) {
	id, err := payments.ParsePaymentID(event.GetPaymentId())
	if err != nil {
		return payments.Taken{}, err //nolint:wrapcheck // the parse names it.
	}
	buyer, err := orders.ParseAccountID(event.GetAccountId())
	if err != nil {
		return payments.Taken{}, err //nolint:wrapcheck // the parse names it.
	}
	target, err := orders.ParseTarget(event.GetTarget().GetSubmissionId(), event.GetTarget().GetFlag())
	if err != nil {
		return payments.Taken{}, err //nolint:wrapcheck // the parse names it.
	}
	plan, err := planOf(event.GetPlan())
	if err != nil {
		return payments.Taken{}, err
	}
	if err := errors.Join(event.GetOrderedAt().CheckValid(), event.GetPaidAt().CheckValid()); err != nil {
		return payments.Taken{}, fmt.Errorf("the payment %s taken: %w", id, err)
	}
	return payments.Taken{
		ID: id, At: event.GetPaidAt().AsTime(),
		Order: orders.Snapshot{Buyer: buyer, Plan: plan, Target: target, AgreedAt: event.GetOrderedAt().AsTime()},
	}, nil
}

func planOf(plan shopv1.Plan) (plans.Plan, error) {
	switch plan {
	case shopv1.Plan_PLAN_WEEK:
		return plans.Week, nil
	case shopv1.Plan_PLAN_MONTH:
		return plans.Month, nil
	case shopv1.Plan_PLAN_YEAR:
		return plans.Year, nil
	case shopv1.Plan_PLAN_UNSPECIFIED:
	}
	return "", fmt.Errorf("%w: %v", plans.ErrInvalidPlan, plan)
}
