package erase_call_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Executor interface {
	Execute(ctx context.Context, id calls.CallID) (calls.Snapshot, error)
}

func New(store calls.Storage, clock cptime.Clock) *UseCase {
	return &UseCase{store: store, clock: clock}
}

type UseCase struct {
	store calls.Storage
	clock cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, id calls.CallID) (calls.Snapshot, error) {
	call, err := u.store.Call(ctx, id)
	if err != nil {
		return calls.Snapshot{}, err //nolint:wrapcheck // the store names it.
	}
	erased := call.Erased(u.clock.Now())
	if err := u.store.Save(ctx, erased); err != nil {
		return calls.Snapshot{}, err //nolint:wrapcheck // the store names it.
	}
	return erased.TakeSnapshot(), nil
}
