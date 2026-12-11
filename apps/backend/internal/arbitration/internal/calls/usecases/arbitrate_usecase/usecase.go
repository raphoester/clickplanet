package arbitrate_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Model interface {
	Ask(ctx context.Context, settings calls.Settings, asked calls.Question) (calls.Reply, error)
}

type Executor interface {
	Execute(ctx context.Context, asked calls.Question) (Out, error)
}

type Out struct {
	Call  calls.Snapshot
	Reply calls.Reply
}

func New(desk calls.Desk, model Model, store calls.Storage, clock cptime.Clock) *UseCase {
	return &UseCase{desk: desk, model: model, store: store, clock: clock}
}

type UseCase struct {
	desk  calls.Desk
	model Model
	store calls.Storage
	clock cptime.Clock
}

// Execute asks the task's model and records the call it answered. Capped, no key, a request the API refused and an
// API out of reach are errors, and record nothing.
func (u *UseCase) Execute(ctx context.Context, asked calls.Question) (Out, error) {
	if err := asked.Validate(); err != nil {
		return Out{}, err //nolint:wrapcheck // the question names it.
	}
	settings, err := u.desk.Settings(asked.Task)
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the desk names it.
	}
	if err := u.desk.Take(asked.Task); err != nil {
		return Out{}, err //nolint:wrapcheck // the desk names it.
	}
	askedAt := u.clock.Now()
	reply, err := u.model.Ask(ctx, settings, asked)
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the model names it.
	}
	id, err := calls.NewCallID()
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the id names it.
	}
	call, err := calls.Answered(id, asked, settings, reply, askedAt, u.clock.Now())
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the call names it.
	}
	if err := u.store.Save(ctx, call); err != nil {
		return Out{}, err //nolint:wrapcheck // the store names it.
	}
	return Out{Call: call.TakeSnapshot(), Reply: reply}, nil
}
