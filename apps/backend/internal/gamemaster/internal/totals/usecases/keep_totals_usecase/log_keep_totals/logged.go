package log_keep_totals

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/totals/usecases/keep_totals_usecase"
)

func New(inner keep_totals_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  keep_totals_usecase.Executor
	logger *slog.Logger
}

var _ keep_totals_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context) ([]season.Number, error) {
	kept, err := l.inner.Execute(ctx)
	for _, number := range kept {
		l.logger.Warn("kept a season's totals", slog.Uint64("season", uint64(number)))
	}
	if err != nil && ctx.Err() == nil {
		l.logger.Error("failed to keep a season's totals", slog.Any("error", err))
	}
	return kept, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
