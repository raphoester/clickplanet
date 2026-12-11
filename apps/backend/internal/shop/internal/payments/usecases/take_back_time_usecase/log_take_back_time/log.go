package log_take_back_time

import (
	"context"
	"errors"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

type Executor interface {
	Execute(ctx context.Context, id payments.PaymentID) error
}

func New(inner Executor, logger *slog.Logger) Log {
	return Log{inner: inner, logger: logger}
}

type Log struct {
	inner  Executor
	logger *slog.Logger
}

func (l Log) Execute(ctx context.Context, id payments.PaymentID) error {
	err := l.inner.Execute(ctx, id)
	switch {
	case err == nil:
		l.logger.InfoContext(ctx, "a payment's time taken back", slog.String("payment", id.String()))
	case errors.Is(err, payments.ErrRefused):
		l.logger.WarnContext(ctx, "the flags module refused to take back a payment's time",
			slog.String("payment", id.String()), slog.Any("error", err))
	default:
		l.logger.ErrorContext(ctx, "failed to ask the flags module to take back a payment's time",
			slog.String("payment", id.String()), slog.Any("error", err))
	}
	return err //nolint:wrapcheck // a decorator adds nothing.
}
