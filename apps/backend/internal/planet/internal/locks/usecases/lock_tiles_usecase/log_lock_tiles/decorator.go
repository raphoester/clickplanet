package log_lock_tiles

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/lock_tiles_usecase"
)

type Executor interface {
	Execute(ctx context.Context, in lock_tiles_usecase.In) error
}

func New(inner Executor, logger *slog.Logger) Logged {
	return Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  Executor
	logger *slog.Logger
}

func (l Logged) Execute(ctx context.Context, in lock_tiles_usecase.In) error {
	err := l.inner.Execute(ctx, in)
	attrs := []any{slog.String("lock", in.Lock.String()), slog.String("board", string(in.Board)), slog.Int("tiles", len(in.Tiles))}
	if err != nil {
		l.logger.Warn("failed to lock tiles", append(attrs, slog.Any("error", err))...)
	} else {
		l.logger.Info("tiles are locked", attrs...)
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
