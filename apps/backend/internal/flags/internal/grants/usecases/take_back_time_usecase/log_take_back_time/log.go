package log_take_back_time

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

type Executor interface {
	Execute(ctx context.Context, id grants.GrantID) error
}

func New(inner Executor, logger *slog.Logger) Log {
	return Log{inner: inner, logger: logger}
}

type Log struct {
	inner  Executor
	logger *slog.Logger
}

func (l Log) Execute(ctx context.Context, id grants.GrantID) error {
	err := l.inner.Execute(ctx, id)
	if err == nil {
		l.logger.InfoContext(ctx, "time paid for taken back", slog.String("grant", id.String()))
	}
	return err //nolint:wrapcheck // a decorator adds nothing.
}
