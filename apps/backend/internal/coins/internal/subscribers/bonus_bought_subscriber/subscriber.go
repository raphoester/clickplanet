package bonus_bought_subscriber

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

var (
	ErrInvalidPurchase = errors.New("not a purchase id")
	ErrUnknownKind     = errors.New("a kind of charge this build does not know")
)

type UseCase interface {
	Execute(ctx context.Context, grant purchases.Grant) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

// Subscriber delivers each purchase the coins told: the fact is the purchase's to-do, acked once planet answered.
type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*coinsv1.BonusBought] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *coinsv1.BonusBought) error {
	id, err := uuid.Parse(event.GetPurchaseId())
	if err != nil {
		return fmt.Errorf("%w: %q", ErrInvalidPurchase, event.GetPurchaseId())
	}
	account, err := wallets.AccountIDOf(event.GetAccountId())
	if err != nil {
		return fmt.Errorf("bonus bought: %w", err)
	}
	kind, known := offers.KindOf(event.GetKind())
	if !known {
		return fmt.Errorf("%w: %s", ErrUnknownKind, event.GetKind())
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, purchases.Grant{ //nolint:wrapcheck // the use case named it.
		Purchase: purchases.ID(id), Account: account, Kind: kind, Quantity: event.GetQuantity(),
	})
}
