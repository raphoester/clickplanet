package payments

import (
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

// Received is a payment as the shop tells it (PaymentReceived): what the flags module grants its time from.
type Received struct {
	ID    PaymentID
	Order orders.Snapshot
	At    time.Time
	// The time it pays for lasts at least until then: an invoice's period and RenewalGrace. Zero for a week.
	LastsUntil time.Time
}

// Fact is the payment as the shop tells it.
func (r Received) Fact() *shopv1.PaymentReceived {
	fact := &shopv1.PaymentReceived{
		PaymentId: r.ID.String(), Plan: planOf(r.Order.Plan), AccountId: r.Order.Buyer.String(),
		OrderedAt: timestamppb.New(r.Order.AgreedAt), PaidAt: timestamppb.New(r.At),
	}
	if kind, id := r.Order.Target.Kept(); kind == orders.SubmissionTarget {
		fact.Target = &shopv1.PaymentReceived_SubmissionId{SubmissionId: id}
	} else {
		fact.Target = &shopv1.PaymentReceived_Flag{Flag: id}
	}
	if !r.LastsUntil.IsZero() {
		fact.LastsUntil = timestamppb.New(r.LastsUntil)
	}
	return fact
}

// ReceivedOf is the payment a PaymentReceived tells.
func ReceivedOf(fact *shopv1.PaymentReceived) (Received, error) {
	id, err := ParsePaymentID(fact.GetPaymentId())
	if err != nil {
		return Received{}, err
	}
	target, err := orders.ParseTarget(fact.GetSubmissionId(), fact.GetFlag())
	if err != nil {
		return Received{}, fmt.Errorf("the payment %s: %w", id, err)
	}
	plan, err := plans.ParsePlan(planNameOf(fact.GetPlan()))
	if err != nil {
		return Received{}, fmt.Errorf("the payment %s: %w", id, err)
	}
	buyer, err := orders.ParseAccountID(fact.GetAccountId())
	if err != nil {
		return Received{}, fmt.Errorf("the payment %s: %w", id, err)
	}
	received := Received{
		ID: id, At: fact.GetPaidAt().AsTime(),
		Order: orders.Snapshot{Buyer: buyer, Plan: plan, Target: target, AgreedAt: fact.GetOrderedAt().AsTime()},
	}
	if until := fact.GetLastsUntil(); until != nil {
		received.LastsUntil = until.AsTime()
	}
	return received, nil
}

func planOf(plan plans.Plan) shopv1.Plan {
	switch plan {
	case plans.Week:
		return shopv1.Plan_PLAN_WEEK
	case plans.Month:
		return shopv1.Plan_PLAN_MONTH
	case plans.Year:
		return shopv1.Plan_PLAN_YEAR
	}
	return shopv1.Plan_PLAN_UNSPECIFIED
}

func planNameOf(plan shopv1.Plan) string {
	switch plan {
	case shopv1.Plan_PLAN_WEEK:
		return string(plans.Week)
	case shopv1.Plan_PLAN_MONTH:
		return string(plans.Month)
	case shopv1.Plan_PLAN_YEAR:
		return string(plans.Year)
	case shopv1.Plan_PLAN_UNSPECIFIED:
	}
	return ""
}
