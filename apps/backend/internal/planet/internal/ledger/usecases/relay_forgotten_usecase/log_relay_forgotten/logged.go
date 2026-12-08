package log_relay_forgotten

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/relay_forgotten_usecase"
)

func New(inner relay_forgotten_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  relay_forgotten_usecase.Executor
	logger *slog.Logger
}

var _ relay_forgotten_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context) (int, error) {
	told, err := l.inner.Execute(ctx)
	if err != nil {
		l.logger.Error("failed to tell the forgotten events, retrying next tick", slog.Any("error", err))
	}
	return told, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
