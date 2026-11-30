package received_subscriber

import (
	"context"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers"
)

type UseCase interface {
	Execute(ctx context.Context, received payments.Received) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

// Subscriber asks the flags module for the time each payment the shop kept bought, and acks only once it answered.
type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*shopv1.PaymentReceived] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *shopv1.PaymentReceived) error {
	received, err := payments.ReceivedOf(event)
	if err != nil {
		return err //nolint:wrapcheck // the parse names it.
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, received) //nolint:wrapcheck // the use case named it.
}
