package set_emails_by_key_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Keys interface {
	AccountOf(ctx context.Context, key keys.Key) (keys.AccountID, error)
}

type Store interface {
	Keep(ctx context.Context, account optouts.AccountID, at time.Time) error
	Forget(ctx context.Context, account optouts.AccountID) error
}

func New(keys Keys, store Store, clock cptime.Clock) *UseCase {
	return &UseCase{keys: keys, store: store, clock: clock}
}

type UseCase struct {
	keys  Keys
	store Store
	clock cptime.Clock
}

// The yes or no of the account a mail's Unsubscribe link names, with no token: the key is the proof. Whoever holds
// the key, a forward of the mail included, may stop and resume that account's marketing emails, and nothing else.
// keys.ErrUnknownKey for a key no account holds: never drawn, or forgotten with its account.
func (u *UseCase) Execute(ctx context.Context, key keys.Key, on bool) error {
	account, err := u.keys.AccountOf(ctx, key)
	switch {
	case errors.Is(err, keys.ErrUnknownKey):
		return keys.ErrUnknownKey
	case err != nil:
		return fmt.Errorf("failed to read whose key it is: %w", err)
	}

	if on {
		if err := u.store.Forget(ctx, account); err != nil {
			return fmt.Errorf("failed to turn the marketing emails of %s back on: %w", account, err)
		}
		return nil
	}
	if err := u.store.Keep(ctx, account, u.clock.Now()); err != nil {
		return fmt.Errorf("failed to stop the marketing emails of %s: %w", account, err)
	}
	return nil
}
