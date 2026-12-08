package forget_takes_by_country_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

type Projection interface {
	Forget(ctx context.Context, account accounts.AccountID) error
}

type UseCase struct {
	projection Projection
}

func New(projection Projection) *UseCase {
	return &UseCase{projection: projection}
}

func (u *UseCase) Execute(ctx context.Context, account accounts.AccountID) error {
	if err := u.projection.Forget(ctx, account); err != nil {
		return fmt.Errorf("failed to forget the account's takes by country: %w", err)
	}
	return nil
}
