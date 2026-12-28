package forget_charges_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func New(store charges.Store) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store charges.Store
}

func (u *UseCase) Execute(ctx context.Context, account cpsession.AccountID) error {
	holder := charges.Holder(account.String())
	if err := u.store.Change(ctx, holder, func(charges.Held) (charges.Held, error) {
		return charges.Held{}, nil
	}); err != nil {
		return fmt.Errorf("failed to forget %s's hand: %w", holder, err)
	}
	return nil
}
