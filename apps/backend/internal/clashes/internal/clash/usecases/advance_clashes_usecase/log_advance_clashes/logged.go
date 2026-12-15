package log_advance_clashes

import (
	"context"
	"errors"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/advance_clashes_usecase"
)

func New(inner advance_clashes_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  advance_clashes_usecase.Executor
	logger *slog.Logger
}

var _ advance_clashes_usecase.Executor = (*Logged)(nil)

// Execute logs each clash whose step failed, with its phase, its failures in a row and when it is tried again.
func (l *Logged) Execute(ctx context.Context) error {
	err := l.inner.Execute(ctx)
	if err == nil || ctx.Err() != nil {
		return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	errs := []error{err}
	if joined, ok := err.(interface{ Unwrap() []error }); ok { //nolint:errorlint // the use case's own errors.Join.
		errs = joined.Unwrap()
	}
	for _, one := range errs {
		var step advance_clashes_usecase.StepFailed
		if !errors.As(one, &step) {
			l.logger.Error("failed to move the clashes on; the next tick tries again", slog.Any("error", one))
			continue
		}
		l.logger.Error("a clash's step failed; it is tried again later",
			slog.String("clash", step.Clash.String()), slog.String("phase", string(step.Phase)),
			slog.Int("failures_in_a_row", step.Failures), slog.Time("next_try", step.Next), slog.Any("error", step.Err))
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
