package purchases

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var ErrRefused = errors.New("the keeper refused the grant for good")

// Grant is what a purchase asks the module that keeps its item, under the purchase's id.
type Grant struct {
	Purchase ID
	Account  wallets.AccountID
	Item     offers.Item
	Quantity uint32
}

// Keeper grants an item once per purchase and answers how many it kept, the same when asked again.
type Keeper interface {
	Grant(ctx context.Context, grant Grant) (uint32, error)
}

func NewKeepers(charges, freezes Keeper) Keepers {
	return Keepers{charges: charges, freezes: freezes}
}

// Keepers hand each item to the module that keeps it: a charge to planet's wallet, a streak freeze to progression.
type Keepers struct {
	charges Keeper
	freezes Keeper
}

func (k Keepers) Grant(ctx context.Context, grant Grant) (uint32, error) {
	if grant.Item == offers.StreakFreeze {
		return k.freezes.Grant(ctx, grant) //nolint:wrapcheck // the keeper named it.
	}
	if grant.Item.Charge() {
		return k.charges.Grant(ctx, grant) //nolint:wrapcheck // the keeper named it.
	}
	return 0, fmt.Errorf("%w: no keeper for %q", ErrRefused, grant.Item)
}
