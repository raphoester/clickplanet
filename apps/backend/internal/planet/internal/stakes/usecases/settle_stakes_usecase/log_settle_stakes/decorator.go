package log_settle_stakes

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes/usecases/settle_stakes_usecase"
)

type Executor interface {
	Execute(ctx context.Context, in settle_stakes_usecase.In) (int, error)
}

func New(inner Executor, logger *slog.Logger) Logged {
	return Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  Executor
	logger *slog.Logger
}

func (l Logged) Execute(ctx context.Context, in settle_stakes_usecase.In) (int, error) {
	moved, err := l.inner.Execute(ctx, in)
	attrs := []any{
		slog.String("stake", in.Stake.String()), slog.String("winner", in.Winner),
		slog.Int("receivers", len(in.Receivers)), slog.Int("moved", moved),
	}
	if err != nil {
		l.logger.Error("failed to settle a stake", append(attrs, slog.Any("error", err))...)
	} else {
		l.logger.Warn("a stake is settled", attrs...)
	}
	return moved, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
