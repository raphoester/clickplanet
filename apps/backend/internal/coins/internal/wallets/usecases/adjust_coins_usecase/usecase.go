package adjust_coins_usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Direction string

const (
	Grant Direction = "grant"
	Take  Direction = "take"
)

type In struct {
	Account   wallets.AccountID
	Direction Direction
	Coins     uint64
	By        wallets.Operator
	Reason    string
	DryRun    bool
}

type Out struct {
	Before uint64
	After  uint64
}

func New(transactioner cpatomic.Transactioner, store wallets.Store, clock cptime.Clock) *UseCase {
	return &UseCase{transactioner: transactioner, store: store, clock: clock}
}

type UseCase struct {
	transactioner cpatomic.Transactioner
	store         wallets.Store
	clock         cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, in In) (Out, error) {
	var out Out
	err := u.transactioner.InTx(ctx, func(ctx context.Context) error {
		wallet, err := u.store.Wallet(ctx, in.Account)
		if err != nil {
			return fmt.Errorf("failed to read the wallet: %w", err)
		}
		changed, entry, err := u.adjusted(wallet, in)
		if err != nil {
			return err
		}
		out = Out{Before: wallet.TakeSnapshot().Balance, After: changed.TakeSnapshot().Balance}
		if in.DryRun {
			return nil
		}
		return u.store.Save(ctx, changed, entry) //nolint:wrapcheck // the store named it.
	})
	return out, err //nolint:wrapcheck // each step named it.
}

func (u *UseCase) adjusted(wallet wallets.Wallet, in In) (wallets.Wallet, wallets.Entry, error) {
	id := wallets.EntryID(uuid.Must(uuid.NewV7()))
	switch in.Direction {
	case Grant:
		return wallet.Granted(id, in.Coins, in.By, in.Reason, u.clock.Now()) //nolint:wrapcheck // the wallet's sentinels are the caller's.
	case Take:
		return wallet.Taken(id, in.Coins, in.By, in.Reason, u.clock.Now()) //nolint:wrapcheck // the wallet's sentinels are the caller's.
	default:
		return wallets.Wallet{}, wallets.Entry{}, fmt.Errorf("%w: %q", ErrUnknownDirection, in.Direction)
	}
}
