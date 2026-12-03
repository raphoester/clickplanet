package keep_days_played_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type In struct {
	Account   wallets.AccountID
	Days      uint64
	DecidedAt time.Time
}

func New(transactioner cpatomic.Transactioner, store played.Store) *UseCase {
	return &UseCase{transactioner: transactioner, store: store}
}

type UseCase struct {
	transactioner cpatomic.Transactioner
	store         played.Store
}

// Execute keeps the days progression told, when decided after the ones kept.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	if err := u.transactioner.InTx(ctx, func(ctx context.Context) error {
		kept, err := u.store.Days(ctx, in.Account)
		if err != nil {
			return err //nolint:wrapcheck // the store named it.
		}
		decided, changed := kept.Decided(in.Days, in.DecidedAt)
		if !changed {
			return nil
		}
		return u.store.Save(ctx, decided) //nolint:wrapcheck // the store named it.
	}); err != nil {
		return fmt.Errorf("failed to keep the days played: %w", err)
	}
	return nil
}
