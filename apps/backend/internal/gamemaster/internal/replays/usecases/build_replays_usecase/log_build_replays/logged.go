package log_build_replays

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays/usecases/build_replays_usecase"
)

func New(inner build_replays_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  build_replays_usecase.Executor
	logger *slog.Logger
}

var _ build_replays_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context) ([]replays.Part, error) {
	built, err := l.inner.Execute(ctx)
	for _, part := range built {
		l.logger.Warn("built a season's replay", slog.Uint64("season", uint64(part.Season)), slog.Bool("finale", part.Finale))
	}
	if err != nil && ctx.Err() == nil {
		l.logger.Error("failed to build a season's replay", slog.Any("error", err))
	}
	return built, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
