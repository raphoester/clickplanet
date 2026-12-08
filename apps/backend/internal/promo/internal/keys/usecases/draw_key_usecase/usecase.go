// Package draw_key_usecase is an account's Unsubscribe key, drawn the first time a mail needs it.
package draw_key_usecase

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	Drawn(ctx context.Context, account keys.AccountID, key keys.Key, at time.Time) (keys.Key, error)
}

func New(store Store, clock cptime.Clock) UseCase {
	return UseCase{store: store, clock: clock}
}

type UseCase struct {
	store Store
	clock cptime.Clock
}

func (u UseCase) KeyFor(ctx context.Context, account keys.AccountID) (keys.Key, error) {
	drawn, err := keys.Draw()
	if err != nil {
		return "", err //nolint:wrapcheck // the draw names it.
	}
	return u.store.Drawn(ctx, account, drawn, u.clock.Now()) //nolint:wrapcheck // the store names it.
}
