package log_move_arena_end

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/move_arena_end_usecase"
)

func New(inner move_arena_end_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  move_arena_end_usecase.Executor
	logger *slog.Logger
}

var _ move_arena_end_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context, id arenas.ID, endsAt time.Time) (arenas.Moving, bool, error) {
	moving, moved, err := l.inner.Execute(ctx, id, endsAt)
	attrs := []any{slog.String("arena", string(id)), slog.Time("endsAt", endsAt)}
	switch {
	case errors.Is(err, arenas.ErrRefused):
		l.logger.Error("refused to move an arena's end", append(attrs, slog.Any("error", err))...)
	case err != nil:
		l.logger.Error("failed to move an arena's end", append(attrs, slog.Any("error", err))...)
	case moved:
		l.logger.Warn("an arena's end moved sooner", attrs...)
	}
	return moving, moved, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
