package record_past_usecase

import (
	"context"
	"errors"
	"time"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
)

type In struct {
	Task      calls.Task
	Subject   calls.Subject
	Content   *arbitrationv1.Content
	Answer    string
	DecidedAt time.Time
	DryRun    bool
}

func New(store calls.Storage) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store calls.Storage
}

// Execute records a case judged before any record, once: false for a subject recorded already.
func (u *UseCase) Execute(ctx context.Context, in In) (bool, error) {
	earlier, err := u.store.CallsOf(ctx, in.Task, in.Subject)
	if err != nil {
		return false, err //nolint:wrapcheck // the store names it.
	}
	call, err := calls.BackfilledCall(in.Task, in.Subject, in.Content, in.Answer, in.DecidedAt, earlier)
	if errors.Is(err, calls.ErrRecordedAlready) {
		return false, nil
	}
	if err != nil || in.DryRun {
		return err == nil, err //nolint:wrapcheck // the call names it.
	}
	return true, u.store.Save(ctx, call) //nolint:wrapcheck // the store names it.
}
