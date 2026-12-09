package log_keep

import (
	"context"
	"log/slog"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
)

func New(inner rooms.Store, logger *slog.Logger) *Logged {
	return &Logged{Store: inner, logger: logger}
}

type Logged struct {
	rooms.Store

	logger *slog.Logger
}

var _ rooms.Store = (*Logged)(nil)

func (l *Logged) Keep(ctx context.Context, batch rooms.Batch) error {
	start := time.Now()
	err := l.Store.Keep(ctx, batch)
	attrs := []any{
		slog.Duration("took", time.Since(start)),
		slog.Int("matches", len(batch.Kept)),
		slog.Int("gone", len(batch.Gone)),
		slog.Int("guests", len(batch.Guests)),
	}
	if err != nil {
		l.logger.Error("failed to keep the rooms, retrying next time", append(attrs, slog.Any("error", err))...)
		return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	l.logger.Debug("kept the rooms", attrs...)
	return nil
}
