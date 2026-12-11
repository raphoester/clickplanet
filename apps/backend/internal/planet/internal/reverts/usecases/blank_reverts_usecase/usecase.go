package blank_reverts_usecase

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	Blank(ctx context.Context, before time.Time) error
}

type Executor interface {
	Execute(ctx context.Context) error
}

func New(store Store, kept time.Duration, clock cptime.Clock) *UseCase {
	return &UseCase{store: store, kept: kept, clock: clock}
}

// UseCase takes the address off each revert of a scope that ended, once the ledger keeps the address of no take it
// reverted.
type UseCase struct {
	store Store
	kept  time.Duration
	clock cptime.Clock
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context) error {
	return u.store.Blank(ctx, u.clock.Now().Add(-u.kept)) //nolint:wrapcheck // the store names what failed.
}
