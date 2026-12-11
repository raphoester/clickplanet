package taken_back_subscriber

import (
	"context"
	"errors"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers"
)

type UseCase interface {
	Execute(ctx context.Context, id payments.PaymentID) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

// Subscriber asks the flags module to take back the time of each payment taken back: acked once it answered.
type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*shopv1.PaymentTakenBack] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *shopv1.PaymentTakenBack) error {
	id, err := payments.ParsePaymentID(event.GetPaymentId())
	if err != nil {
		return err //nolint:wrapcheck // the parse names it.
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	err = s.useCase.Execute(ctx, id)
	if errors.Is(err, payments.ErrRefused) {
		return nil
	}
	return err //nolint:wrapcheck // the use case named it.
}
