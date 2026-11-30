package log_refund_refused

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

type Executor interface {
	Execute(ctx context.Context, id payments.PaymentID) error
}

func New(inner Executor, logger *slog.Logger) Log {
	return Log{inner: inner, logger: logger}
}

// Log says each refund of a payment the flags module refused.
type Log struct {
	inner  Executor
	logger *slog.Logger
}

func (l Log) Execute(ctx context.Context, id payments.PaymentID) error {
	err := l.inner.Execute(ctx, id)
	if err != nil {
		l.logger.ErrorContext(ctx, "failed to refund a payment refused", slog.String("payment", id.String()),
			slog.Any("error", err))
		return err //nolint:wrapcheck // a decorator adds nothing.
	}
	l.logger.InfoContext(ctx, "a payment refused refunded", slog.String("payment", id.String()))
	return nil
}
