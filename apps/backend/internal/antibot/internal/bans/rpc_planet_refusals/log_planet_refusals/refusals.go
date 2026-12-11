package log_planet_refusals

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
)

func New(inner bans.Enforcer, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

// A refusal for good is told here and nowhere else: its fact is acked and never tried again.
type Logged struct {
	inner  bans.Enforcer
	logger *slog.Logger
}

var _ bans.Enforcer = (*Logged)(nil)

func (l *Logged) Enforce(ctx context.Context, caller bans.Caller, until, at time.Time) error {
	err := l.inner.Enforce(ctx, caller, until, at)
	attrs := []any{
		slog.String("scope", caller.Scope), slog.String("account", caller.Account),
		slog.Time("until", until), slog.Time("decided_at", at), slog.Any("error", err),
	}
	switch {
	case errors.Is(err, bans.ErrRefused):
		l.logger.Error("planet refused a ban for good", attrs...)
	case err != nil:
		l.logger.Warn("failed to tell planet a ban", attrs...)
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
