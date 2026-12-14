package log_advance_clashes

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/advance_clashes_usecase"
)

func New(inner advance_clashes_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  advance_clashes_usecase.Executor
	logger *slog.Logger
}

var _ advance_clashes_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context) error {
	err := l.inner.Execute(ctx)
	if err != nil && ctx.Err() == nil {
		l.logger.Error("failed to move the clashes on; the next tick tries again", slog.Any("error", err))
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
