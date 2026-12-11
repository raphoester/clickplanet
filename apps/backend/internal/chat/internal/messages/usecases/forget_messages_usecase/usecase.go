package forget_messages_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

type Forgetter interface {
	Forget(ctx context.Context, account messages.AccountID) error
}

func New(sent Forgetter) *UseCase {
	return &UseCase{sent: sent}
}

type UseCase struct {
	sent Forgetter
}

// What the account said stays, with no account, address or user agent: the person goes, the content stays.
func (u *UseCase) Execute(ctx context.Context, account messages.AccountID) error {
	if err := u.sent.Forget(ctx, account); err != nil {
		return fmt.Errorf("failed to take the account off its messages: %w", err)
	}
	return nil
}
