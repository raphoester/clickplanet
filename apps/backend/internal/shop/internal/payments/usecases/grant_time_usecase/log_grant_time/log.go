package log_grant_time

import (
	"context"
	"errors"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

type Executor interface {
	Execute(ctx context.Context, taken payments.Taken) error
}

func New(inner Executor, logger *slog.Logger) Log {
	return Log{inner: inner, logger: logger}
}

// Log says what the flags module answered for each payment's time: the operator answers for each payment.
type Log struct {
	inner  Executor
	logger *slog.Logger
}

func (l Log) Execute(ctx context.Context, taken payments.Taken) error {
	err := l.inner.Execute(ctx, taken)
	attributes := []any{slog.String("payment", taken.ID.String()), slog.String("account", taken.Order.Buyer.String())}
	switch {
	case err == nil:
		l.logger.InfoContext(ctx, "a payment's time granted", attributes...)
	case errors.Is(err, payments.ErrRefused):
		l.logger.WarnContext(ctx, "the flags module refused a payment's time: it is refunded",
			append(attributes, slog.Any("error", err))...)
	default:
		l.logger.ErrorContext(ctx, "failed to ask the flags module for a payment's time",
			append(attributes, slog.Any("error", err))...)
	}
	return err //nolint:wrapcheck // a decorator adds nothing.
}
