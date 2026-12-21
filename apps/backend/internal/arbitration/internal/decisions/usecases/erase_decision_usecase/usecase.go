package erase_decision_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Executor interface {
	Execute(ctx context.Context, id decisions.DecisionID) (decisions.Snapshot, error)
}

func New(tx cpatomic.Transactioner, store decisions.Storage, clock cptime.Clock) *UseCase {
	return &UseCase{tx: tx, store: store, clock: clock}
}

type UseCase struct {
	tx cpatomic.Transactioner

	store decisions.Storage
	clock cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, id decisions.DecisionID) (decisions.Snapshot, error) {
	var result decisions.Snapshot
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		decision, err := u.store.Decision(ctx, id)
		if err != nil {
			return err //nolint:wrapcheck // the store names it.
		}
		erased := decision.Erased(u.clock.Now())
		if err := u.store.Save(ctx, erased); err != nil {
			return err //nolint:wrapcheck // the store names it.
		}
		result = erased.TakeSnapshot()
		return nil
	})
	if err != nil {
		return decisions.Snapshot{}, fmt.Errorf("erase decision: %w", err)
	}
	return result, nil
}
