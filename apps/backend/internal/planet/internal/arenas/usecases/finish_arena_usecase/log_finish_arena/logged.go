package log_finish_arena

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/finish_arena_usecase"
)

func New(inner finish_arena_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  finish_arena_usecase.Executor
	logger *slog.Logger
}

var _ finish_arena_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context) (arenas.Finishing, bool, error) {
	finishing, finished, err := l.inner.Execute(ctx)
	switch {
	case err != nil:
		l.logger.Error("failed to finish an arena", slog.Any("error", err))
	case finished:
		l.logger.Warn("an arena finished: its map takes no play",
			slog.String("arena", string(finishing.ID)), slog.Time("finishedAt", finishing.FinishedAt))
	}
	return finishing, finished, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
