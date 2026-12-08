package anonymize_push_asks_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
)

func New(kept pushasks.Store) *UseCase {
	return &UseCase{asks: kept}
}

type UseCase struct {
	asks pushasks.Store
}

func (u *UseCase) Execute(ctx context.Context, account pushasks.AccountID) error {
	found, err := u.asks.Of(ctx, account)
	if err != nil {
		return fmt.Errorf("failed to read the account's push asks: %w", err)
	}

	if err := u.asks.Save(ctx, pushasks.AllAnonymized(found)...); err != nil {
		return fmt.Errorf("failed to anonymize the account's push asks: %w", err)
	}
	return nil
}
