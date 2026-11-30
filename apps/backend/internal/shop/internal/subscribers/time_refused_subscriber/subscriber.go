package time_refused_subscriber

import (
	"context"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refuse_payment_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers"
)

// When the flags module tells a refusal with no why, from a build before it told one.
const unsaid = "the flags module refused it"

type UseCase interface {
	Execute(ctx context.Context, in refuse_payment_usecase.In) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

// Subscriber keeps refused a payment the flags module tells it refused: time held that could not open at the approval,
// or a refusal a call already answered, which changes nothing the second time.
type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*flagsv1.TimeRefused] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *flagsv1.TimeRefused) error {
	id, err := payments.PaymentOfGrant(event.GetGrantId())
	if err != nil {
		return err //nolint:wrapcheck // the parse names it.
	}
	why := event.GetWhy()
	if why == "" {
		why = unsaid
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, refuse_payment_usecase.In{ //nolint:wrapcheck // the use case named it.
		Payment: id, Why: why, At: event.GetRefusedAt().AsTime(),
	})
}
