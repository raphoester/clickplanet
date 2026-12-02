package forget_purchases_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

func New(store purchases.Store) UseCase {
	return UseCase{store: store}
}

type UseCase struct {
	store purchases.Store
}

func (u UseCase) Execute(ctx context.Context, account wallets.AccountID) error {
	return u.store.Forget(ctx, account) //nolint:wrapcheck // the store named it.
}
