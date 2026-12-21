package wallet

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

type Withdrawal struct {
	Submission, Flag orders.Target
	At               time.Time
	Spends           []ID
	Direct           []payments.PaymentID
}

type ReturnStore interface {
	ReturnSpend(ctx context.Context, id ID, withdrawn Withdrawal) error
	CreditDirect(ctx context.Context, payment payments.Snapshot, amount uint32, at time.Time) error
}

type FlagReturns struct {
	Tx        cpatomic.Transactioner
	Payments  payments.Store
	Store     ReturnStore
	Live      bool
	ModeKnown bool
}

func (r FlagReturns) Execute(ctx context.Context, w Withdrawal) error {
	if w.Submission.Submission() == "" || w.At.IsZero() {
		return ErrInvalid
	}
	var failures []error
	for _, id := range w.Spends {
		if !validID(string(id)) {
			failures = append(failures, fmt.Errorf("%w: invalid spend %q", ErrInvalid, id))
			continue
		}
		if err := r.Store.ReturnSpend(ctx, id, w); err != nil {
			failures = append(failures, fmt.Errorf("return flag spend %s: %w", id, err))
		}
	}
	if !r.ModeKnown {
		return errors.Join(failures...)
	}
	for _, id := range w.Direct {
		if err := r.Tx.InTx(ctx, func(ctx context.Context) error {
			paid, err := r.Payments.Payment(ctx, id)
			if err != nil {
				return fmt.Errorf("read direct payment: %w", err)
			}
			p := paid.TakeSnapshot()
			if p.State != payments.Paid || p.LiveMode == nil || *p.LiveMode != r.Live ||
				(p.Order.Target != w.Submission && p.Order.Target != w.Flag) {
				return nil
			}
			amount, err := FlagValue(p.Order.Plan)
			if err != nil {
				return err
			}
			claimed, err := r.Payments.ClaimReturn(ctx, id, payments.Shekels)
			if err != nil {
				return fmt.Errorf("reserve Shekel return: %w", err)
			}
			if !claimed {
				return nil
			}
			return r.Store.CreditDirect(ctx, p, amount, w.At)
		}); err != nil {
			failures = append(failures, fmt.Errorf("credit direct flag payment %s: %w", id, err))
		}
	}
	return errors.Join(failures...)
}

func FlagValue(plan plans.Plan) (uint32, error) {
	for _, offer := range flagOffers() {
		if offer.SKU == "flag."+string(plan) && offer.Cost > 0 {
			return offer.Cost, nil
		}
	}
	return 0, fmt.Errorf("%w: no Shekel value for %s", ErrUnknown, plan)
}
