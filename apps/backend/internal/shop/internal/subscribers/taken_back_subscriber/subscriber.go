package taken_back_subscriber

import (
	"context"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/recall_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers"
)

type UseCase interface {
	Execute(ctx context.Context, in recall_time_usecase.In) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

// Subscriber asks the flags module for the time of each payment taken back, and acks only once it answered.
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

	return s.useCase.Execute(ctx, recall_time_usecase.In{ //nolint:wrapcheck // the use case named it.
		Payment: id, At: event.GetDecidedAt().AsTime(),
	})
}
