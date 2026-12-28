package buy_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Shelf interface {
	Sold(ctx context.Context, account wallets.AccountID, wanted offers.Offer) (offers.Offer, error)
}

type In struct {
	Account wallets.AccountID
	Request purchases.RequestID
	Wanted  offers.Offer
}

type Out struct {
	Balance uint64
}

func New(
	transactioner cpatomic.Transactioner, wallets wallets.Store, purchases purchases.Store, shelf Shelf,
	outbox cpatomic.Outbox, clock cptime.Clock,
) *UseCase {
	return &UseCase{
		transactioner: transactioner, wallets: wallets, purchases: purchases, shelf: shelf, outbox: outbox, clock: clock,
	}
}

type UseCase struct {
	transactioner cpatomic.Transactioner
	wallets       wallets.Store
	purchases     purchases.Store
	shelf         Shelf
	outbox        cpatomic.Outbox
	clock         cptime.Clock
}

// Execute takes the price and tells the purchase in one transaction, under the wallet's lock, so two buys never spend
// one coin twice. A request sent again buys nothing more.
func (u *UseCase) Execute(ctx context.Context, in In) (Out, error) {
	id := purchases.IDOf(in.Account, in.Request)
	offer, refused := u.shelf.Sold(ctx, in.Account, in.Wanted)

	var out Out
	err := u.transactioner.InTx(ctx, func(ctx context.Context) error {
		wallet, err := u.wallets.Wallet(ctx, in.Account)
		if err != nil {
			return fmt.Errorf("failed to read the wallet: %w", err)
		}
		out = Out{Balance: wallet.TakeSnapshot().Balance}

		kept, err := u.purchases.Purchase(ctx, id)
		if err == nil {
			return kept.Again(in.Wanted) //nolint:wrapcheck // the purchase's sentinel is the caller's.
		}
		if !errors.Is(err, purchases.ErrNoPurchase) {
			return fmt.Errorf("failed to read the purchase: %w", err)
		}
		if refused != nil {
			return fmt.Errorf("cannot buy %d %s: %w", in.Wanted.Quantity, in.Wanted.Item, refused)
		}
		if offer.Item.Capacity() {
			storage, err := u.purchases.Storage(ctx, in.Account, offer.Item)
			if err != nil {
				return fmt.Errorf("failed to check for an earlier upgrade: %w", err)
			}
			if storage.Pending || offer.Quantity != storage.Level+1 {
				return fmt.Errorf("%w: %s level %d", purchases.ErrNotNextLevel, offer.Item, offer.Quantity)
			}
		}

		bought, paid, debit, err := purchases.Bought(id, offer, wallet, u.clock.Now())
		if err != nil {
			return err //nolint:wrapcheck // the wallet's sentinels are the caller's.
		}
		if err := u.wallets.Save(ctx, paid, debit); err != nil {
			return err //nolint:wrapcheck // the store named it.
		}
		if err := u.purchases.Save(ctx, bought); err != nil {
			return err //nolint:wrapcheck // the store named it.
		}
		out = Out{Balance: paid.TakeSnapshot().Balance}
		return u.outbox.Record(ctx, bought.Told()) //nolint:wrapcheck // the outbox named it.
	})
	return out, err //nolint:wrapcheck // each step named it.
}
