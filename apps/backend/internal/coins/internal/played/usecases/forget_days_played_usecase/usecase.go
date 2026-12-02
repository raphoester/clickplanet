package forget_days_played_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

func New(store played.Store) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store played.Store
}

func (u *UseCase) Execute(ctx context.Context, account wallets.AccountID) error {
	return u.store.Forget(ctx, account) //nolint:wrapcheck // the store named it.
}
