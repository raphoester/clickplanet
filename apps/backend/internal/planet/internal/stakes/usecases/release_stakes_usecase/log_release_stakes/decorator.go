package log_release_stakes

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
)

type Executor interface {
	Execute(ctx context.Context, id stakes.ID) error
}

func New(inner Executor, logger *slog.Logger) Logged {
	return Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  Executor
	logger *slog.Logger
}

func (l Logged) Execute(ctx context.Context, id stakes.ID) error {
	err := l.inner.Execute(ctx, id)
	if err != nil {
		l.logger.Warn("failed to release a stake", slog.String("stake", id.String()), slog.Any("error", err))
	} else {
		l.logger.Info("a stake is released", slog.String("stake", id.String()))
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
