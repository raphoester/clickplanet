package log_grant_time

import (
	"context"
	"errors"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

type Executor interface {
	Execute(ctx context.Context, paid grants.Paid) error
}

func New(inner Executor, logger *slog.Logger) Log {
	return Log{inner: inner, logger: logger}
}

// Log says what each payment's time did: a payment is rare, and the operator answers for each.
type Log struct {
	inner  Executor
	logger *slog.Logger
}

func (l Log) Execute(ctx context.Context, paid grants.Paid) error {
	err := l.inner.Execute(ctx, paid)
	attributes := []any{
		slog.String("grant", paid.Grant.String()), slog.String("period", string(paid.Period)),
		slog.String("account", paid.By.String()),
	}
	if id, ok := paid.Target.Submission(); ok {
		attributes = append(attributes, slog.String("submission", id.String()))
	}
	if id, ok := paid.Target.Flag(); ok {
		attributes = append(attributes, slog.String("flag", id.String()))
	}
	switch {
	case err == nil:
		l.logger.InfoContext(ctx, "time paid for granted", attributes...)
	case errors.Is(err, grants.ErrRefused):
		l.logger.WarnContext(ctx, "a payment granted no time: the rules refused it",
			append(attributes, slog.Any("error", err))...)
	}
	return err //nolint:wrapcheck // a decorator adds nothing.
}
