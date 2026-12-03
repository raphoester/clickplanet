package forget_flag_time_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

func New(store flagtime.Store) UseCase {
	return UseCase{store: store}
}

type UseCase struct {
	store flagtime.Store
}

func (u UseCase) Execute(ctx context.Context, account wallets.AccountID) error {
	return u.store.Forget(ctx, account) //nolint:wrapcheck // the store named it.
}
