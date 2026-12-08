package log_allegiances

import (
	"context"
	"errors"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type Allegiances interface {
	Played(ctx context.Context, payer clicks.Payer, asked string) (string, error)
}

func New(inner Allegiances, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  Allegiances
	logger *slog.Logger
}

func (l *Logged) Played(ctx context.Context, payer clicks.Payer, asked string) (string, error) {
	flag, err := l.inner.Played(ctx, payer, asked)
	if errors.Is(err, allegiances.ErrUnread) {
		l.logger.Error("a flag could not be read, so the caller plays on for the flag it asked", slog.Any("error", err))
	}
	return flag, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
