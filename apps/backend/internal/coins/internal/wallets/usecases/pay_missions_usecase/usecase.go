package pay_missions_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type In struct {
	Account wallets.AccountID
	Done    wallets.MissionsDone
}

func New(transactioner cpatomic.Transactioner, store wallets.Store, rated rates.Store, clock cptime.Clock) *UseCase {
	return &UseCase{transactioner: transactioner, store: store, rates: rated, clock: clock}
}

type UseCase struct {
	transactioner cpatomic.Transactioner
	store         wallets.Store
	rates         rates.Store
	clock         cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, in In) error {
	err := u.transactioner.InTx(ctx, func(ctx context.Context) error {
		rated, err := u.rates.Rates(ctx)
		if err != nil {
			return fmt.Errorf("failed to read the coin rates: %w", err)
		}
		wallet, err := u.store.Wallet(ctx, in.Account)
		if err != nil {
			return fmt.Errorf("failed to read the wallet: %w", err)
		}
		paid, entries, changed, err := wallet.Paid(in.Done, rated, u.clock.Now())
		if err != nil {
			return fmt.Errorf("failed to pay the missions done: %w", err)
		}
		if !changed {
			return nil
		}
		return u.store.Save(ctx, paid, entries...) //nolint:wrapcheck // the store named it.
	})
	if errors.Is(err, wallets.ErrEntryKept) {
		return nil
	}
	return err //nolint:wrapcheck // each step named it.
}
