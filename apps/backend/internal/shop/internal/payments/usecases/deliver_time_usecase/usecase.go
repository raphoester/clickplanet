package deliver_time_usecase

import (
	"context"
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refuse_payment_usecase"
)

// Flags grants a payment's time, once per payment: asked again, it answers the same. payments.Refusal for a refusal
// for good.
type Flags interface {
	GrantTime(ctx context.Context, received payments.Received) error
}

type Refusals interface {
	Execute(ctx context.Context, in refuse_payment_usecase.In) error
}

func New(clock cptime.Clock, flags Flags, refusals Refusals) *UseCase {
	return &UseCase{clock: clock, flags: flags, refusals: refusals}
}

type UseCase struct {
	clock    cptime.Clock
	flags    Flags
	refusals Refusals
}

// Execute asks the flags module for the time a payment bought. A refusal for good is the shop's to keep: the payment is
// refused, and told so, for its money to go back. Any other error is no answer: the payment is asked for again.
func (u *UseCase) Execute(ctx context.Context, received payments.Received) error {
	err := u.flags.GrantTime(ctx, received)
	var refusal payments.Refusal
	if !errors.As(err, &refusal) {
		return err //nolint:wrapcheck // the flags' adapter named it.
	}
	return u.refusals.Execute(ctx, refuse_payment_usecase.In{ //nolint:wrapcheck // the use case named it.
		Payment: received.ID, Why: refusal.Why, At: u.clock.Now(),
	})
}
