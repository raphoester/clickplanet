package forget_front_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

type Fronts interface {
	Forget(ctx context.Context, account accounts.AccountID) error
}

type UseCase struct {
	fronts Fronts
}

func New(fronts Fronts) *UseCase {
	return &UseCase{fronts: fronts}
}

func (u *UseCase) Execute(ctx context.Context, account accounts.AccountID) error {
	if err := u.fronts.Forget(ctx, account); err != nil {
		return fmt.Errorf("failed to forget the account's front: %w", err)
	}
	return nil
}
