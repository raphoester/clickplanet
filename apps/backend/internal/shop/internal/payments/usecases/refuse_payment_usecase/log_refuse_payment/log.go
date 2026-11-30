package log_refuse_payment

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refuse_payment_usecase"
)

type Executor interface {
	Execute(ctx context.Context, in refuse_payment_usecase.In) error
}

func New(inner Executor, logger *slog.Logger) Log {
	return Log{inner: inner, logger: logger}
}

// Log says each payment the flags module refused: a payment is rare, and the operator answers for each.
type Log struct {
	inner  Executor
	logger *slog.Logger
}

func (l Log) Execute(ctx context.Context, in refuse_payment_usecase.In) error {
	err := l.inner.Execute(ctx, in)
	attributes := []any{slog.String("payment", in.Payment.String()), slog.String("why", in.Why)}
	if err != nil {
		l.logger.ErrorContext(ctx, "failed to keep a payment refused", append(attributes, slog.Any("error", err))...)
		return err //nolint:wrapcheck // a decorator adds nothing.
	}
	l.logger.WarnContext(ctx, "a payment the flags module refused: its money goes back", attributes...)
	return nil
}
