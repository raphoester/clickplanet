package log_deliver_time

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

type Executor interface {
	Execute(ctx context.Context, received payments.Received) error
}

func New(inner Executor, logger *slog.Logger) Log {
	return Log{inner: inner, logger: logger}
}

// Log says each payment's time the flags module answered for: a payment is rare, and the operator answers for each.
type Log struct {
	inner  Executor
	logger *slog.Logger
}

func (l Log) Execute(ctx context.Context, received payments.Received) error {
	err := l.inner.Execute(ctx, received)
	attributes := []any{
		slog.String("payment", received.ID.String()), slog.String("account", received.Order.Buyer.String()),
		slog.String("plan", string(received.Order.Plan)), slog.String("submission", received.Order.Target.Submission()),
		slog.String("flag", received.Order.Target.Flag()), slog.Time("lasts_until", received.LastsUntil),
	}
	if err != nil {
		l.logger.ErrorContext(ctx, "failed to ask the flags module for a payment's time",
			append(attributes, slog.Any("error", err))...)
		return err //nolint:wrapcheck // a decorator adds nothing.
	}
	l.logger.InfoContext(ctx, "a payment's time answered by the flags module", attributes...)
	return nil
}
