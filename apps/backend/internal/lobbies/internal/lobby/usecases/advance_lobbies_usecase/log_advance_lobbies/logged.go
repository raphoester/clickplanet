package log_advance_lobbies

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/advance_lobbies_usecase"
)

func New(inner advance_lobbies_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  advance_lobbies_usecase.Executor
	logger *slog.Logger
}

var _ advance_lobbies_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context) error {
	err := l.inner.Execute(ctx)
	if err != nil && ctx.Err() == nil {
		l.logger.Error("failed to move the lobbies on; the next tick tries again", slog.Any("error", err))
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
