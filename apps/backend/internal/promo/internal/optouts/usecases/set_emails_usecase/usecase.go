package set_emails_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	Keep(ctx context.Context, account optouts.AccountID, at time.Time) error
	Forget(ctx context.Context, account optouts.AccountID) error
}

func New(store Store, clock cptime.Clock) *UseCase {
	return &UseCase{store: store, clock: clock}
}

type UseCase struct {
	store Store
	clock cptime.Clock
}

type In struct {
	Account optouts.AccountID
	// The session token's linked claim: the account signed in with a provider or an emailed code.
	Linked bool
	On     bool
}

// The caller's own yes or no, from its page: the box at sign-in left unticked, or the switch in You.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	if !in.Linked {
		return optouts.ErrGuest
	}
	if in.On {
		if err := u.store.Forget(ctx, in.Account); err != nil {
			return fmt.Errorf("failed to turn the marketing emails of %s back on: %w", in.Account, err)
		}
		return nil
	}
	if err := u.store.Keep(ctx, in.Account, u.clock.Now()); err != nil {
		return fmt.Errorf("failed to stop the marketing emails of %s: %w", in.Account, err)
	}
	return nil
}
