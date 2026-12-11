package log_blank_reverts

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/blank_reverts_usecase"
)

func New(inner blank_reverts_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  blank_reverts_usecase.Executor
	logger *slog.Logger
}

var _ blank_reverts_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context) error {
	err := l.inner.Execute(ctx)
	if err != nil && ctx.Err() == nil {
		l.logger.Error("failed to blank the addresses of the reverts", slog.Any("error", err))
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
