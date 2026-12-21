package arbitrate_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Model interface {
	Ask(ctx context.Context, settings decisions.Settings, asked decisions.Question) (decisions.Reply, error)
}

type Executor interface {
	Execute(ctx context.Context, asked decisions.Question) (Out, error)
}

type Out struct {
	Decision decisions.Snapshot
	Reply    decisions.Reply
}

func New(desk decisions.Desk, model Model, store decisions.Storage, clock cptime.Clock) *UseCase {
	return &UseCase{desk: desk, model: model, store: store, clock: clock}
}

type UseCase struct {
	desk  decisions.Desk
	model Model
	store decisions.Storage
	clock cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, asked decisions.Question) (Out, error) {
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
	id, err := decisions.NewDecisionID()
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the id names it.
	}
	decision, err := decisions.Answered(id, asked, settings, reply, askedAt, u.clock.Now())
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the decision names it.
	}
	if err := u.store.Save(ctx, decision); err != nil {
		return Out{}, err //nolint:wrapcheck // the store names it.
	}
	return Out{Decision: decision.TakeSnapshot(), Reply: reply}, nil
}
