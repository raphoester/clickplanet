package forget_sequences_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
)

type Store interface {
	Forget(ctx context.Context, account sequences.AccountID) error
}

func New(store Store) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store Store
}

// Player forgot the account: its sequences go with it, and its mailings with them. A second time deletes nothing.
func (u *UseCase) Execute(ctx context.Context, account sequences.AccountID) error {
	if err := u.store.Forget(ctx, account); err != nil {
		return fmt.Errorf("failed to forget sequences of %s: %w", account, err)
	}
	return nil
}
