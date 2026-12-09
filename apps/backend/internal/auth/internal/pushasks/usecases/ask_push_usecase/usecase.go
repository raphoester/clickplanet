package ask_push_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Accounts interface {
	accounts.SessionFinder
	accounts.AccountFinder
}

func New(
	transactioner cpatomic.Transactioner,
	known Accounts,
	asks pushasks.Store,
	ids pushasks.IDProvider,
	clock cptime.Clock,
) *UseCase {
	return &UseCase{transactioner: transactioner, accounts: known, asks: asks, ids: ids, clock: clock}
}

type UseCase struct {
	transactioner cpatomic.Transactioner
	accounts      Accounts
	asks          pushasks.Store
	ids           pushasks.IDProvider
	clock         cptime.Clock
}

// A newcomer is not asked: the card is for an account made on an earlier day.
func (u *UseCase) Execute(ctx context.Context, cookieHeader string, device pushasks.Device, prompts bool) (bool, error) {
	now := u.clock.Now()
	session, err := accounts.Caller(ctx, u.accounts, cookieHeader, now)
	if err != nil {
		return false, fmt.Errorf("failed to find the caller: %w", err)
	}
	account, err := u.accounts.Account(ctx, session.Account())
	if err != nil {
		return false, fmt.Errorf("failed to find the caller's account: %w", err)
	}
	if !account.Returning(now) {
		return false, nil
	}

	id, err := u.ids.NewID()
	if err != nil {
		return false, fmt.Errorf("failed to get a push ask id: %w", err)
	}
	asked := true
	err = u.transactioner.InTx(ctx, func(ctx context.Context) error {
		kept, err := u.asks.Of(ctx, account.ID())
		if err != nil {
			return fmt.Errorf("failed to read the account's push asks: %w", err)
		}
		shown, err := kept.Shown(id, account.ID(), device, prompts, now)
		if errors.Is(err, pushasks.ErrNotAskable) {
			asked = false
			return nil
		}
		if err != nil {
			return err //nolint:wrapcheck // the rule's own error.
		}
		if err := u.asks.Save(ctx, shown); err != nil {
			return fmt.Errorf("failed to save the push ask: %w", err)
		}
		return nil
	})
	if err != nil {
		return false, err //nolint:wrapcheck // wrapped inside.
	}
	return asked, nil
}
