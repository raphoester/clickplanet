package wallets

import (
	"context"
	"errors"
)

var ErrEntryKept = errors.New("this entry is in the ledger already")

type Store interface {
	Wallet(ctx context.Context, account AccountID) (Wallet, error)
	Save(ctx context.Context, wallet Wallet, entries ...Entry) error
	Forget(ctx context.Context, account AccountID) error
}
