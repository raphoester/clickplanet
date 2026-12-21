package wallet

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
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
	if w.Submission.Submission() == "" || w.Flag.Flag() == "" || w.At.IsZero() {
		return ErrInvalid
	}
	for _, id := range w.Spends {
		if !validID(string(id)) {
			return ErrInvalid
		}
		if err := r.Store.ReturnSpend(ctx, id, w); err != nil {
			return fmt.Errorf("return flag spend %s: %w", id, err)
		}
	}
	if !r.ModeKnown {
		return nil
	}
	for _, id := range w.Direct {
		if err := r.Tx.InTx(ctx, func(ctx context.Context) error {
			paid, err := r.Payments.Payment(ctx, id)
			if errors.Is(err, payments.ErrUnknownPayment) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("read direct payment: %w", err)
			}
			p := paid.TakeSnapshot()
			if p.State != payments.Paid || p.LiveMode == nil || *p.LiveMode != r.Live ||
				(p.Order.Target != w.Submission && p.Order.Target != w.Flag) {
				return nil
			}
			for _, offer := range flagOffers() {
				if offer.SKU == "flag."+string(p.Order.Plan) {
					return r.Store.CreditDirect(ctx, p, offer.Cost, w.At)
				}
			}
			return nil
		}); err != nil {
			return fmt.Errorf("credit direct flag payment %s: %w", id, err)
		}
	}
	return nil
}
