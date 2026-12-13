package locks

import "context"

type Store interface {
	Lock(ctx context.Context, id ID) (Lock, bool, error)
	Open(ctx context.Context) ([]Lock, error)
	Save(ctx context.Context, locks ...Lock) error
	Transfer(ctx context.Context, id TransferID) (Transfer, bool, error)
	SaveTransfer(ctx context.Context, transfer Transfer) error
}
