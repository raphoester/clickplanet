package forget_writers_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

type Forgetter interface {
	ForgetWriter(ctx context.Context, account messages.AccountID) error
}

func New(writers Forgetter) *UseCase {
	return &UseCase{writers: writers}
}

type UseCase struct {
	writers Forgetter
}

func (u *UseCase) Execute(ctx context.Context, account messages.AccountID) error {
	if err := u.writers.ForgetWriter(ctx, account); err != nil {
		return fmt.Errorf("failed to forget the account in the rooms: %w", err)
	}
	return nil
}
