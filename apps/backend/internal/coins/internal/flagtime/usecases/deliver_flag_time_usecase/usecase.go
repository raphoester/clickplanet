package deliver_flag_time_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func New(
	transactioner cpatomic.Transactioner, credits flagtime.Credits, wallets wallets.Store, purchases flagtime.Store,
	clock cptime.Clock,
) *UseCase {
	return &UseCase{transactioner: transactioner, credits: credits, wallets: wallets, purchases: purchases, clock: clock}
}

type UseCase struct {
	transactioner cpatomic.Transactioner
	credits       flagtime.Credits
	wallets       wallets.Store
	purchases     flagtime.Store
	clock         cptime.Clock
}

// Execute asks the flags module to hold the flag time, then keeps the purchase delivered; a refusal for good pays its
// price back. Any other error is no answer: the purchase is asked again. Told again, it pays nothing back twice.
func (u *UseCase) Execute(ctx context.Context, credit flagtime.Credit) error {
	refused := u.credits.Hold(ctx, credit)
	if refused != nil && !errors.Is(refused, flagtime.ErrRefused) {
		return fmt.Errorf("failed to hold flag time purchase %s: %w", credit.Purchase, refused)
	}

	err := u.transactioner.InTx(ctx, func(ctx context.Context) error {
		purchase, err := u.purchases.Purchase(ctx, credit.Purchase)
		if err != nil {
			return err //nolint:wrapcheck // the store named it.
		}
		if refused == nil {
			held, err := purchase.Held()
			if err != nil {
				return err //nolint:wrapcheck // the purchase's sentinels are the caller's.
			}
			return u.purchases.Save(ctx, held) //nolint:wrapcheck // the store named it.
		}
		wallet, err := u.wallets.Wallet(ctx, credit.Account)
		if err != nil {
			return fmt.Errorf("failed to read the wallet: %w", err)
		}
		back, refunded, entry, err := purchase.Refused(wallet, u.clock.Now())
		if err != nil {
			return err //nolint:wrapcheck // the purchase's sentinels are the caller's.
		}
		if err := u.wallets.Save(ctx, refunded, entry); err != nil {
			return err //nolint:wrapcheck // the store named it.
		}
		return u.purchases.Save(ctx, back) //nolint:wrapcheck // the store named it.
	})
	if errors.Is(err, flagtime.ErrDelivered) || errors.Is(err, flagtime.ErrNoPurchase) {
		return nil
	}
	return err //nolint:wrapcheck // each step named it.
}
