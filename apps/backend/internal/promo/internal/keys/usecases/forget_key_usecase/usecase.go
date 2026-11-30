package forget_key_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
)

type Store interface {
	Forget(ctx context.Context, account keys.AccountID) error
}

func New(store Store) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store Store
}

// Player forgot the account: its key goes with it, and a mail's link that named it is a key no account holds. A
// second time deletes nothing.
func (u *UseCase) Execute(ctx context.Context, account keys.AccountID) error {
	if err := u.store.Forget(ctx, account); err != nil {
		return fmt.Errorf("failed to forget the unsubscribe key of %s: %w", account, err)
	}
	return nil
}
