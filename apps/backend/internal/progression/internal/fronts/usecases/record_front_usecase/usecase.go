package record_front_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
)

type Fronts interface {
	Record(ctx context.Context, account accounts.AccountID, change fronts.Change) error
}

type In struct {
	Account accounts.AccountID
	Change  fronts.Change
}

type UseCase struct {
	fronts Fronts
}

func New(fronts Fronts) *UseCase {
	return &UseCase{fronts: fronts}
}

func (u *UseCase) Execute(ctx context.Context, in In) error {
	if err := u.fronts.Record(ctx, in.Account, in.Change); err != nil {
		return fmt.Errorf("failed to record the account's front: %w", err)
	}
	return nil
}
