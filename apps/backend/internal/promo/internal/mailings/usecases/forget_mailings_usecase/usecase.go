package forget_mailings_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
)

type Store interface {
	Forget(ctx context.Context, account mailings.AccountID) error
}

func New(store Store) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store Store
}

// Player forgot the account: the mails it was sent go with it. A second time deletes nothing.
func (u *UseCase) Execute(ctx context.Context, account mailings.AccountID) error {
	if err := u.store.Forget(ctx, account); err != nil {
		return fmt.Errorf("failed to forget mailings of %s: %w", account, err)
	}
	return nil
}
