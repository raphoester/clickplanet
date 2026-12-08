package purchases

import (
	"context"
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var ErrNoPurchase = errors.New("no such purchase")

type Store interface {
	// Purchase is ErrNoPurchase for one never saved.
	Purchase(ctx context.Context, id ID) (Purchase, error)
	Save(ctx context.Context, purchase Purchase) error
	Forget(ctx context.Context, account wallets.AccountID) error
}
