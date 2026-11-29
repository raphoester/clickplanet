package approved_subscriber

import (
	"context"
	"errors"
	"log/slog"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type UseCase interface {
	Execute(ctx context.Context, submission string) error
}

func New(useCase UseCase, logger *slog.Logger) Subscriber {
	return Subscriber{useCase: useCase, logger: logger}
}

// Subscriber opens an approved submission's flag with the time paid while it waited.
type Subscriber struct {
	useCase UseCase
	logger  *slog.Logger
}

var _ cpredis.Handler[*flagsv1.SubmissionApproved] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *flagsv1.SubmissionApproved) error {
	err := s.useCase.Execute(ctx, event.GetSubmissionId())
	attributes := []any{slog.String("submission", event.GetSubmissionId()), slog.Any("error", err)}
	switch {
	case err == nil:
		return nil
	// Paid for, and no try again opens it (a name a flag took since the approval): kept refused and told, so the shop
	// refunds each payment.
	case errors.Is(err, grants.ErrRefused):
		s.logger.Warn("time paid for an approved flag bought nothing: the shop refunds it", attributes...)
		return nil
	// No try again releases anything: no submission is approved under this id.
	case errors.Is(err, submissions.ErrUnknownSubmission), errors.Is(err, grants.ErrStillWaiting):
		s.logger.Error("an approval was heard of a submission gone or waiting: nothing was released", attributes...)
		return nil
	default:
		return err //nolint:wrapcheck // the use case named it.
	}
}
