package purchases

import (
	"context"
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var ErrNoPurchase = errors.New("no such purchase")

// Storage is one item's highest delivered level and whether the next purchase is still in flight.
type Storage struct {
	Level   uint32
	Pending bool
}

type Store interface {
	// Purchase is ErrNoPurchase for one never saved.
	Purchase(ctx context.Context, id ID) (Purchase, error)
	Storage(ctx context.Context, account wallets.AccountID, item offers.Item) (Storage, error)
	Save(ctx context.Context, purchase Purchase) error
	Forget(ctx context.Context, account wallets.AccountID) error
}
