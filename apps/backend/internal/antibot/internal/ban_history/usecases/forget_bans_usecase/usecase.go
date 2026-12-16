package forget_bans_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/ban_history"
)

type History interface {
	Forget(ctx context.Context, account ban_history.AccountID) error
}

func New(history History) *UseCase {
	return &UseCase{history: history}
}

type UseCase struct {
	history History
}

func (u *UseCase) Execute(ctx context.Context, account ban_history.AccountID) error {
	return u.history.Forget(ctx, account) //nolint:wrapcheck // the projection named it.
}
