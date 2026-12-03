package flag_time_bought_subscriber

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

var (
	ErrInvalidPurchase = errors.New("not a purchase id")
	ErrUnknownPeriod   = errors.New("a period of flag time this build does not know")
)

type UseCase interface {
	Execute(ctx context.Context, credit flagtime.Credit) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

// Subscriber delivers each flag time purchase the coins told: the fact is the purchase's to-do, acked once the flags
// module answered.
type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*coinsv1.FlagTimeBought] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *coinsv1.FlagTimeBought) error {
	id, err := uuid.Parse(event.GetPurchaseId())
	if err != nil {
		return fmt.Errorf("%w: %q", ErrInvalidPurchase, event.GetPurchaseId())
	}
	account, err := wallets.AccountIDOf(event.GetAccountId())
	if err != nil {
		return fmt.Errorf("flag time bought: %w", err)
	}
	period, known := flagtime.PeriodOf(event.GetPeriod())
	if !known {
		return fmt.Errorf("%w: %s", ErrUnknownPeriod, event.GetPeriod())
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, flagtime.Credit{ //nolint:wrapcheck // the use case named it.
		Purchase: flagtime.ID(id), Account: account, Period: period,
	})
}
