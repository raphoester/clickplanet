package offers

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

// Locks are the kinds the buyer's level has not unlocked yet: progression's word on it.
type Locks interface {
	Locked(ctx context.Context, account cpsession.AccountID) ([]Kind, error)
}

func NewShelf(store Store, locks Locks) Shelf {
	return Shelf{store: store, locks: locks}
}

// Shelf is what the shop sells an account now: the offers on sale, of the kinds its level unlocked.
type Shelf struct {
	store Store
	locks Locks
}

func (s Shelf) Sold(ctx context.Context, account cpsession.AccountID, wanted Offer) (Offer, error) {
	onSale, err := s.store.Offers(ctx)
	if err != nil {
		return Offer{}, fmt.Errorf("failed to read the offers: %w", err)
	}
	locked, err := s.locks.Locked(ctx, account)
	if err != nil {
		return Offer{}, fmt.Errorf("failed to read what %s has not unlocked: %w", account, err)
	}
	return onSale.Sold(wanted, locked)
}
