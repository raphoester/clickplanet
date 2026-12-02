package purchases

import (
	"context"
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var ErrRefused = errors.New("planet refused the grant for good")

// Grant is what a purchase asks planet's wallet, under the purchase's id.
type Grant struct {
	Purchase ID
	Account  wallets.AccountID
	Kind     offers.Kind
	Quantity uint32
}

// Planet grants the charges once per purchase and answers how many the hand kept, the same when asked again.
type Planet interface {
	Grant(ctx context.Context, grant Grant) (uint32, error)
}
