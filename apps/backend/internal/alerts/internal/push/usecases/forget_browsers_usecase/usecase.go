package forget_browsers_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type Store interface {
	ForgetSubscriptionsOf(ctx context.Context, account push.AccountID) error
	SendsOf(ctx context.Context, account push.AccountID) ([]push.Send, error)
	SaveSends(ctx context.Context, sends ...push.Send) error
}

func New(store Store, transactioner cpatomic.Transactioner) *UseCase {
	return &UseCase{store: store, transactioner: transactioner}
}

type UseCase struct {
	store         Store
	transactioner cpatomic.Transactioner
}

// A deleted account's browsers are forgotten, and its sends kept with no account, so a count never shrinks.
func (u *UseCase) Execute(ctx context.Context, account push.AccountID) error {
	return u.transactioner.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // wrapped inside.
		if err := u.store.ForgetSubscriptionsOf(ctx, account); err != nil {
			return fmt.Errorf("failed to forget the account's browsers: %w", err)
		}
		sends, err := u.store.SendsOf(ctx, account)
		if err != nil {
			return fmt.Errorf("failed to read the account's sends: %w", err)
		}
		anonymized := make([]push.Send, 0, len(sends))
		for _, send := range sends {
			anonymized = append(anonymized, send.Anonymized())
		}
		if err := u.store.SaveSends(ctx, anonymized...); err != nil {
			return fmt.Errorf("failed to anonymize the account's sends: %w", err)
		}
		return nil
	})
}
