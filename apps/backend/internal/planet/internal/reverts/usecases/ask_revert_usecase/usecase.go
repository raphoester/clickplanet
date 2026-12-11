package ask_revert_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	Add(ctx context.Context, revert reverts.Revert) error
}

type Executor interface {
	Execute(ctx context.Context, in In) (reverts.Revert, error)
}

type In struct {
	Scope   string
	Account string
	DryRun  bool
	By      reverts.Operator
}

func New(store Store, ids reverts.IDProvider, clock cptime.Clock) *UseCase {
	return &UseCase{store: store, ids: ids, clock: clock}
}

// UseCase keeps a revert as it is asked: the runner gives the tiles back later.
type UseCase struct {
	store Store
	ids   reverts.IDProvider
	clock cptime.Clock
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context, in In) (reverts.Revert, error) {
	caller, err := ledger.ParseCaller(in.Scope, in.Account)
	if err != nil {
		return reverts.Revert{}, fmt.Errorf("cannot revert: %w", err)
	}
	id, err := u.ids.NewID()
	if err != nil {
		return reverts.Revert{}, fmt.Errorf("failed to name the revert: %w", err)
	}
	revert := reverts.Asked(id, caller, in.DryRun, in.By, u.clock.Now())
	if err := u.store.Add(ctx, revert); err != nil {
		return reverts.Revert{}, err //nolint:wrapcheck // the store names the revert.
	}
	return revert, nil
}
