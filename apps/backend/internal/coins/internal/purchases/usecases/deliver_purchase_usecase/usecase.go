package deliver_purchase_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func New(
	transactioner cpatomic.Transactioner, planet purchases.Planet, wallets wallets.Store, purchases purchases.Store,
	clock cptime.Clock,
) *UseCase {
	return &UseCase{transactioner: transactioner, planet: planet, wallets: wallets, purchases: purchases, clock: clock}
}

type UseCase struct {
	transactioner cpatomic.Transactioner
	planet        purchases.Planet
	wallets       wallets.Store
	purchases     purchases.Store
	clock         cptime.Clock
}

// Execute asks planet for the charges, then pays back what the hand did not keep. A refusal for good keeps nothing.
// Any other error is no answer: the purchase is asked again. Told again, it pays nothing back twice.
func (u *UseCase) Execute(ctx context.Context, grant purchases.Grant) error {
	kept, err := u.planet.Grant(ctx, grant)
	if err != nil && !errors.Is(err, purchases.ErrRefused) {
		return fmt.Errorf("failed to grant purchase %s: %w", grant.Purchase, err)
	}

	err = u.transactioner.InTx(ctx, func(ctx context.Context) error {
		wallet, err := u.wallets.Wallet(ctx, grant.Account)
		if err != nil {
			return fmt.Errorf("failed to read the wallet: %w", err)
		}
		purchase, err := u.purchases.Purchase(ctx, grant.Purchase)
		if err != nil {
			return err //nolint:wrapcheck // the store named it.
		}
		delivered, refunded, refunds, err := purchase.Delivered(kept, wallet, u.clock.Now())
		if err != nil {
			return err //nolint:wrapcheck // the purchase's sentinels are the caller's.
		}
		if len(refunds) > 0 {
			if err := u.wallets.Save(ctx, refunded, refunds...); err != nil {
				return err //nolint:wrapcheck // the store named it.
			}
		}
		return u.purchases.Save(ctx, delivered) //nolint:wrapcheck // the store named it.
	})
	if errors.Is(err, purchases.ErrDelivered) || errors.Is(err, purchases.ErrNoPurchase) {
		return nil
	}
	return err //nolint:wrapcheck // each step named it.
}
