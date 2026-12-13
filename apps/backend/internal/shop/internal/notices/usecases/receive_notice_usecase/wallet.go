package receive_notice_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Receiver interface {
	Execute(context.Context, notices.Notice) error
}

type TopUps interface {
	LiveMode() bool
	Confirm(context.Context, wallet.Notice) error
	Reverse(context.Context, wallet.Reversal) (bool, error)
}

type WithWallet struct {
	Next   Receiver
	Wallet TopUps
}

// An untagged charge or dispute may arrive before the first receipt. Let the
// wallet remember the intent even if an older sale also needs to check it.
func (u WithWallet) Execute(ctx context.Context, n notices.Notice) error {
	if n.Kind != notices.TopUp && n.Kind != notices.TopUpRefund && n.Reversal.Intent == "" {
		return u.Next.Execute(ctx, n)
	}
	if n.LiveMode == nil || *n.LiveMode != u.Wallet.LiveMode() {
		return fmt.Errorf("%w: missing or mismatched wallet mode", notices.ErrInvalidNote)
	}
	if n.Kind == notices.TopUp {
		if err := u.Wallet.Confirm(ctx, n.TopUp); err != nil {
			return fmt.Errorf("confirm top-up %s: %w", n.TopUp.Order, err)
		}
		return nil
	}
	matched, err := u.Wallet.Reverse(ctx, n.Reversal)
	if err != nil {
		return fmt.Errorf("reverse top-up: %w", err)
	}
	if matched || n.Kind == notices.TopUpRefund {
		return nil
	}
	return u.Next.Execute(ctx, n)
}
