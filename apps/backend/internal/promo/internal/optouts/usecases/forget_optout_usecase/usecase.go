package forget_optout_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
)

type Store interface {
	Forget(ctx context.Context, account optouts.AccountID) error
}

func New(store Store) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store Store
}

// Player forgot the account: its no goes with it. A second time deletes nothing.
func (u *UseCase) Execute(ctx context.Context, account optouts.AccountID) error {
	if err := u.store.Forget(ctx, account); err != nil {
		return fmt.Errorf("failed to forget the opt-out of %s: %w", account, err)
	}
	return nil
}
