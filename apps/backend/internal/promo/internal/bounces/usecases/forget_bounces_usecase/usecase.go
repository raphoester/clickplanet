package forget_bounces_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/bounces"
)

type Store interface {
	Forget(ctx context.Context, account bounces.AccountID) error
}

func New(store Store) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store Store
}

// Player forgot the account: its addresses that bounced go with it. A second time deletes nothing.
func (u *UseCase) Execute(ctx context.Context, account bounces.AccountID) error {
	if err := u.store.Forget(ctx, account); err != nil {
		return fmt.Errorf("failed to forget the addresses that bounced of %s: %w", account, err)
	}
	return nil
}
