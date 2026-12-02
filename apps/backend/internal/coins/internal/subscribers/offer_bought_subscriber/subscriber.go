package offer_bought_subscriber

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

var ErrInvalidPurchase = errors.New("not a purchase id")

type UseCase interface {
	Execute(ctx context.Context, grant purchases.Grant) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

// Subscriber delivers each purchase the coins told: the fact is the purchase's to-do, acked once its keeper answered.
type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*coinsv1.OfferBought] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *coinsv1.OfferBought) error {
	id, err := uuid.Parse(event.GetPurchaseId())
	if err != nil {
		return fmt.Errorf("%w: %q", ErrInvalidPurchase, event.GetPurchaseId())
	}
	account, err := wallets.AccountIDOf(event.GetAccountId())
	if err != nil {
		return fmt.Errorf("offer bought: %w", err)
	}
	offer, err := offers.OfferOf(event.GetOffer(), "offer")
	if err != nil {
		return fmt.Errorf("offer bought: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, purchases.Grant{ //nolint:wrapcheck // the use case named it.
		Purchase: purchases.ID(id), Account: account, Item: offer.Item, Quantity: offer.Quantity,
	})
}
