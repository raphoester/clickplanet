package log_unlock_tiles

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
)

type Executor interface {
	Execute(ctx context.Context, id locks.ID) error
}

func New(inner Executor, logger *slog.Logger) Logged {
	return Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  Executor
	logger *slog.Logger
}

func (l Logged) Execute(ctx context.Context, id locks.ID) error {
	err := l.inner.Execute(ctx, id)
	if err != nil {
		l.logger.Warn("failed to unlock tiles", slog.String("lock", id.String()), slog.Any("error", err))
	} else {
		l.logger.Info("tiles are unlocked", slog.String("lock", id.String()))
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
