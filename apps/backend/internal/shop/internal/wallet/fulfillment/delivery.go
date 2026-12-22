package fulfillment

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_paid_time"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_payables"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Checkout interface {
	HoldForSpend(ctx context.Context, buyer orders.AccountID, target orders.Target) ([]orders.Target, func(), error)
}

type Progression interface {
	GetStreakRepair(context.Context, *connect.Request[progressionv1.InternalGetStreakRepairRequest],
	) (*connect.Response[progressionv1.InternalGetStreakRepairResponse], error)
	RepairStreak(context.Context, *connect.Request[progressionv1.InternalRepairStreakRequest],
	) (*connect.Response[progressionv1.InternalRepairStreakResponse], error)
	GrantFreezes(context.Context, *connect.Request[progressionv1.InternalGrantFreezesRequest],
	) (*connect.Response[progressionv1.InternalGrantFreezesResponse], error)
}

type Delivery struct {
	checkout    Checkout
	paidTime    rpc_paid_time.PaidTime
	progression Progression
}

var _ wallet.Fulfillment = Delivery{}

func New(checkout Checkout, flags rpc_paid_time.Flags, progression Progression) Delivery {
	return Delivery{checkout: checkout, paidTime: rpc_paid_time.New(flags), progression: progression}
}

func (f Delivery) BrokenStreak(ctx context.Context, buyer orders.AccountID) (wallet.BrokenStreak, error) {
	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()
	res, err := f.progression.GetStreakRepair(ctx, connect.NewRequest(&progressionv1.InternalGetStreakRepairRequest{
		AccountId: buyer.String(),
	}))
	if err != nil {
		return wallet.BrokenStreak{}, fmt.Errorf("ask progression for the last loss: %w", err)
	}
	return wallet.BrokenStreak{LostOn: res.Msg.GetLostOn(), Days: res.Msg.GetDays()}, nil
}

func period(sku string) plans.Plan {
	switch sku {
	case "flag.week":
		return plans.Week
	case "flag.month":
		return plans.Month
	case "flag.year":
		return plans.Year
	}
	return ""
}

// Preflight runs only before a new debit. A successful grant can itself make its target
// unpayable, so recovery always asks for the original grant again without this check.
func (f Delivery) Preflight(ctx context.Context, d wallet.Delivery) ([]orders.Target, func(), error) {
	if (d.SKU == "freeze" || d.SKU == wallet.RepairSKU) && d.Target == (orders.Target{}) {
		return nil, func() {}, nil
	}
	if period(d.SKU) == "" || d.Target == (orders.Target{}) {
		return nil, nil, wallet.ErrInvalid
	}
	same, release, err := f.checkout.HoldForSpend(ctx, d.Buyer, d.Target)
	var pending *create_checkout_usecase.InProgress
	switch {
	case err == nil:
		return same, release, nil
	case errors.Is(err, rpc_payables.ErrNotPayable), errors.Is(err, rpc_payables.ErrNotYours),
		errors.Is(err, rpc_payables.ErrUnknown), errors.Is(err, renewals.ErrRenewing),
		errors.Is(err, create_checkout_usecase.ErrChoosing), errors.As(err, &pending):
		return nil, nil, wallet.ErrUnavailable
	default:
		return nil, nil, fmt.Errorf("check whether the flag can be paid for: %w", err)
	}
}

// The ID belongs to the committed debit. Buyer-supplied request IDs can repeat across accounts.
func grant(id wallet.ID) string { return "shekels:" + string(id) }

func (f Delivery) Deliver(ctx context.Context, d wallet.Delivery) (bool, error) {
	if d.ID == "" {
		return false, wallet.ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()
	if d.SKU == "freeze" && d.Target == (orders.Target{}) {
		return f.freeze(ctx, d)
	}
	if d.SKU == wallet.RepairSKU && d.Target == (orders.Target{}) {
		res, err := f.progression.RepairStreak(ctx, connect.NewRequest(&progressionv1.InternalRepairStreakRequest{
			GrantId: grant(d.ID), AccountId: d.Buyer.String(), LostOn: d.RepairDay,
			AgreedAt: timestamppb.New(d.AgreedAt), ExpiresAt: timestamppb.New(d.RepairExpiresAt),
		}))
		if connect.CodeOf(err) == connect.CodeInvalidArgument || connect.CodeOf(err) == connect.CodeFailedPrecondition {
			return true, nil
		}
		if err != nil {
			return false, fmt.Errorf("repair the streak: %w", err)
		}
		return !res.Msg.GetRepaired(), nil
	}
	plan := period(d.SKU)
	if plan == "" || d.Target == (orders.Target{}) {
		return false, wallet.ErrInvalid
	}
	order := orders.Snapshot{Buyer: d.Buyer, Plan: plan, Target: d.Target, AgreedAt: d.AgreedAt}
	err := f.paidTime.GrantOrder(ctx, grant(d.ID), order, d.AgreedAt)
	if errors.Is(err, payments.ErrRefused) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("grant the spend's time: %w", err)
	}
	return false, nil
}

func (f Delivery) freeze(ctx context.Context, d wallet.Delivery) (bool, error) {
	res, err := f.progression.GrantFreezes(ctx, connect.NewRequest(&progressionv1.InternalGrantFreezesRequest{
		GrantId: grant(d.ID), AccountId: d.Buyer.String(), Freezes: 1,
	}))
	switch connect.CodeOf(err) {
	case connect.CodeFailedPrecondition, connect.CodeInvalidArgument:
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("grant the spend's freeze: %w", err)
	}
	switch res.Msg.GetKept() {
	case 0:
		return true, nil
	case 1:
		return false, nil
	}
	return false, fmt.Errorf("unexpected number of freezes kept: %d", res.Msg.GetKept())
}

// TakeBack also records a cancellation before a delayed grant. Wait for acknowledgement
// before restoring the balance, since a rejected submission can later be reopened.
func (f Delivery) TakeBack(ctx context.Context, d wallet.Delivery) error {
	if d.ID == "" || d.Target.Submission() == "" || period(d.SKU) == "" {
		return wallet.ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()
	if err := f.paidTime.Revoke(ctx, grant(d.ID)); err != nil {
		return fmt.Errorf("take back the rejected submission's time: %w", err)
	}
	return nil
}
