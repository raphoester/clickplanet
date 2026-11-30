package log_recall_time

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/recall_time_usecase"
)

type Executor interface {
	Execute(ctx context.Context, in recall_time_usecase.In) error
}

func New(inner Executor, logger *slog.Logger) Log {
	return Log{inner: inner, logger: logger}
}

// Log says each payment's time taken back: a refund is rare, and the operator answers for each.
type Log struct {
	inner  Executor
	logger *slog.Logger
}

func (l Log) Execute(ctx context.Context, in recall_time_usecase.In) error {
	err := l.inner.Execute(ctx, in)
	if err != nil {
		l.logger.ErrorContext(ctx, "failed to ask the flags module for a payment's time back",
			slog.String("payment", in.Payment.String()), slog.Any("error", err))
		return err //nolint:wrapcheck // a decorator adds nothing.
	}
	l.logger.InfoContext(ctx, "a payment's time taken back by the flags module", slog.String("payment", in.Payment.String()))
	return nil
}
