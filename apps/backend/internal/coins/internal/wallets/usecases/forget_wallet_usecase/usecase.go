package forget_wallet_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

func New(store wallets.Store) UseCase {
	return UseCase{store: store}
}

type UseCase struct {
	store wallets.Store
}

func (u UseCase) Execute(ctx context.Context, account wallets.AccountID) error {
	return u.store.Forget(ctx, account) //nolint:wrapcheck // the store named it.
}
