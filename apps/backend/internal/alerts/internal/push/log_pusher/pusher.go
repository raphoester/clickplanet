package log_pusher

import (
	"context"
	"errors"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
)

type Pusher interface {
	Push(ctx context.Context, to push.Subscription, payload []byte) error
}

func New(inner Pusher, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

// A send that failed is told here and nowhere else: nothing tries it again.
type Logged struct {
	inner  Pusher
	logger *slog.Logger
}

func (l *Logged) Push(ctx context.Context, to push.Subscription, payload []byte) error {
	err := l.inner.Push(ctx, to, payload)
	kept := to.TakeSnapshot()
	switch {
	case errors.Is(err, push.ErrGone):
		l.logger.Info("a browser the push service forgot is forgotten",
			slog.String("account", kept.Account.String()), slog.String("device", string(kept.Device)), slog.Any("reason", err))
	case err != nil:
		l.logger.Warn("failed to send an attack alert to a browser",
			slog.String("account", kept.Account.String()), slog.String("device", string(kept.Device)), slog.Any("error", err))
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
