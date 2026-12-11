package refused_subscriber

import (
	"context"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

type UseCase interface {
	Execute(ctx context.Context, id payments.PaymentID) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

// Subscriber refunds a payment the flags module refused.
type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*shopv1.PaymentRefused] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *shopv1.PaymentRefused) error {
	id, err := payments.ParsePaymentID(event.GetPaymentId())
	if err != nil {
		return err //nolint:wrapcheck // the parse names it.
	}
	return s.useCase.Execute(ctx, id) //nolint:wrapcheck // the use case named it.
}
