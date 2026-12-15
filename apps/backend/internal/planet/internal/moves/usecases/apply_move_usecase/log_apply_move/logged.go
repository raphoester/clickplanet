package log_apply_move

import (
	"context"
	"log/slog"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/apply_move_usecase"
)

func New(inner apply_move_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  apply_move_usecase.Executor
	logger *slog.Logger
}

var _ apply_move_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context) (apply_move_usecase.Out, error) {
	started := time.Now()
	out, err := l.inner.Execute(ctx)
	kept := out.Move.TakeSnapshot()
	attrs := []any{
		slog.String("account", kept.Account.String()), slog.String("season", kept.Season), slog.String("flag", kept.Flag),
		slog.Int("tiles", out.Tiles), slog.Duration("took", time.Since(started)),
	}
	if err != nil {
		if ctx.Err() == nil {
			l.logger.Error("failed to apply a seasonal move", append(attrs, slog.Any("error", err))...)
		}
		return out, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	switch out.Outcome {
	case apply_move_usecase.Applied:
		l.logger.Info("applied a seasonal move", attrs...)
	case apply_move_usecase.Dropped:
		l.logger.Warn("dropped a seasonal move: the moves closed before the map could take it", attrs...)
	case apply_move_usecase.Idle, apply_move_usecase.Waiting:
	}
	return out, nil
}
