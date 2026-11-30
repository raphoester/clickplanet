package refund_refused_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

type Refunder interface {
	Refund(ctx context.Context, intent payments.IntentID) error
	Cancel(ctx context.Context, id renewals.SubscriptionID) error
}

func New(paid payments.Store, renewed renewals.Store, stripe Refunder) *UseCase {
	return &UseCase{paid: paid, renewed: renewed, stripe: stripe}
}

type UseCase struct {
	paid    payments.Store
	renewed renewals.Store
	stripe  Refunder
}

// Execute refunds in full a payment the shop kept refused: it bought no time, so Stripe's refund takes nothing back.
// What may still charge for its order is cancelled first: the subscription its invoice was paid for, whether its own
// event came or not, then the buyer's other renewals of its target. The order never buys time, so a next charge would
// be refused too, and a renewal that runs keeps every other player from claiming the flag. Heard again, Stripe answers
// each call as done already; a payment taken back since is not refunded twice.
func (u *UseCase) Execute(ctx context.Context, id payments.PaymentID) error {
	payment, err := u.paid.Payment(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to read the payment refused: %w", err)
	}
	cancelled, own := payment.Subscription()
	if own {
		if err := u.stripe.Cancel(ctx, cancelled); err != nil {
			return err //nolint:wrapcheck // the gateway names it.
		}
	}
	order := payment.TakeSnapshot().Order
	renewing, err := u.renewed.OfTarget(ctx, order.Target)
	if err != nil {
		return fmt.Errorf("failed to read the renewals of the payment refused: %w", err)
	}
	for _, subscription := range renewals.CancellableOf(renewing, order.Buyer) {
		if own && subscription == cancelled {
			continue
		}
		if err := u.stripe.Cancel(ctx, subscription); err != nil {
			return err //nolint:wrapcheck // the gateway names it.
		}
	}
	intent, ok := payment.Refundable()
	if !ok {
		return nil
	}
	return u.stripe.Refund(ctx, intent) //nolint:wrapcheck // the gateway names it.
}
