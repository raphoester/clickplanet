package log_bonuses_levels

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
)

func New(inner levels.Bonuses, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  levels.Bonuses
	logger *slog.Logger
}

var _ levels.Bonuses = (*Logged)(nil)

func (l *Logged) KeepUnlocks(ctx context.Context, account accounts.AccountID, kinds []levels.Kind, at time.Time) error {
	err := l.inner.KeepUnlocks(ctx, account, kinds, at)
	if errors.Is(err, levels.ErrRefused) {
		l.logger.Error("the bonuses module refused an account's unlocks for good", slog.String("account", account.String()),
			slog.Any("kinds", kinds), slog.Time("decided_at", at), slog.Any("error", err))
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}

func (l *Logged) PayLevelUp(ctx context.Context, account accounts.AccountID, level levels.Level, unlocked []levels.Kind) error {
	err := l.inner.PayLevelUp(ctx, account, level, unlocked)
	if errors.Is(err, levels.ErrRefused) {
		l.logger.Error("the bonuses module refused a level-up for good", slog.String("account", account.String()),
			slog.Uint64("level", uint64(level)), slog.Any("unlocked", unlocked), slog.Any("error", err))
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
