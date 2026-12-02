package offers

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

// Unlocks are the kinds the buyer has: the ones open to everyone and the ones its level unlocked, the bonuses' word on
// it, as progression told them.
type Unlocks interface {
	Unlocked(ctx context.Context, account cpsession.AccountID) ([]Item, error)
}

func NewShelf(store Store, unlocks Unlocks) Shelf {
	return Shelf{store: store, unlocks: unlocks}
}

// Shelf is what the shop sells an account now: the offers on sale, of the kinds it unlocked.
type Shelf struct {
	store   Store
	unlocks Unlocks
}

func (s Shelf) Sold(ctx context.Context, account cpsession.AccountID, wanted Offer) (Offer, error) {
	onSale, err := s.store.Offers(ctx)
	if err != nil {
		return Offer{}, fmt.Errorf("failed to read the offers: %w", err)
	}
	unlocked, err := s.unlocks.Unlocked(ctx, account)
	if err != nil {
		return Offer{}, fmt.Errorf("failed to read what %s has unlocked: %w", account, err)
	}
	return onSale.Sold(wanted, unlocked)
}
