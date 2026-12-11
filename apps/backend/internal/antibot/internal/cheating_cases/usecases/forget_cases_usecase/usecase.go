package forget_cases_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
)

type Cases interface {
	Forget(ctx context.Context, account cheating_cases.AccountID) error
}

func New(cases Cases) *UseCase {
	return &UseCase{cases: cases}
}

type UseCase struct {
	cases Cases
}

func (u *UseCase) Execute(ctx context.Context, account cheating_cases.AccountID) error {
	return u.cases.Forget(ctx, account) //nolint:wrapcheck // the projection named it.
}
