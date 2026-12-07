package log_end_finished_battle

import (
	"context"
	"log/slog"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/usecases/end_finished_battle_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
)

func New(inner end_finished_battle_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  end_finished_battle_usecase.Executor
	logger *slog.Logger
}

var _ end_finished_battle_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context, arena moments.RoundID, finishedAt time.Time) (end_finished_battle_usecase.Ended, error) {
	ended, err := l.inner.Execute(ctx, arena, finishedAt)
	attrs := []any{slog.String("arena", string(arena)), slog.String("finishedAt", finishedAt.UTC().Format(time.RFC3339))}
	switch {
	case err != nil:
		l.logger.Error("failed to end the battle whose arena finished", append(attrs, slog.Any("error", err))...)
	case ended.Moved:
		l.logger.Warn("the battle ends sooner: its arena finished", append(attrs,
			slog.String("entry", ended.Entry.String()), slog.String("endsAt", ended.EndsAt.UTC().Format(time.RFC3339)))...)
	default:
		l.logger.Info("an arena finished whose battle no longer plays or ends by then", attrs...)
	}
	return ended, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
