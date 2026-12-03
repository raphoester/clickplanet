package flagtime

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

type Store interface {
	// Purchase is ErrNoPurchase for one never saved.
	Purchase(ctx context.Context, id ID) (Purchase, error)
	Save(ctx context.Context, purchase Purchase) error
	Forget(ctx context.Context, account wallets.AccountID) error
}

// SaleStore keeps the flag time half of coins.rules.
type SaleStore interface {
	Sale(ctx context.Context) (Sale, error)
	Save(ctx context.Context, sale Sale) error
}
