package answer_permission_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func New(
	transactioner cpatomic.Transactioner,
	sessions accounts.SessionFinder,
	asks pushasks.Store,
	ids pushasks.IDProvider,
	clock cptime.Clock,
) *UseCase {
	return &UseCase{transactioner: transactioner, sessions: sessions, asks: asks, ids: ids, clock: clock}
}

type UseCase struct {
	transactioner cpatomic.Transactioner
	sessions      accounts.SessionFinder
	asks          pushasks.Store
	ids           pushasks.IDProvider
	clock         cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, cookieHeader string, granted bool, device pushasks.Device) error {
	now := u.clock.Now()
	session, err := accounts.Caller(ctx, u.sessions, cookieHeader, now)
	if err != nil {
		return fmt.Errorf("failed to find the caller: %w", err)
	}
	id, err := u.ids.NewID()
	if err != nil {
		return fmt.Errorf("failed to get a push ask id: %w", err)
	}

	return u.transactioner.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // wrapped inside.
		kept, err := u.asks.Of(ctx, session.Account())
		if err != nil {
			return fmt.Errorf("failed to read the account's push asks: %w", err)
		}
		permission, err := kept.Permitted(id, session.Account(), granted, device, now)
		if err != nil {
			return err //nolint:wrapcheck // the rule's own error.
		}
		if err := u.asks.Save(ctx, permission); err != nil {
			return fmt.Errorf("failed to save the browser's answer: %w", err)
		}
		return nil
	})
}
