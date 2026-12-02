package flagtime

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

// Played is the days an account played, as progression last told the coins.
type Played interface {
	DaysPlayed(ctx context.Context, account wallets.AccountID) (uint64, error)
}

func NewShelf(sales SaleStore, played Played) Shelf {
	return Shelf{sales: sales, played: played}
}

// Shelf is the flag time on sale and who may buy it.
type Shelf struct {
	sales  SaleStore
	played Played
}

func (s Shelf) Sold(ctx context.Context, account wallets.AccountID, wanted Offer) (Offer, error) {
	sale, err := s.sales.Sale(ctx)
	if err != nil {
		return Offer{}, fmt.Errorf("failed to read the flag time on sale: %w", err)
	}
	played, err := s.played.DaysPlayed(ctx, account)
	if err != nil {
		return Offer{}, fmt.Errorf("failed to read the days played: %w", err)
	}
	return sale.Sold(wanted, played)
}
