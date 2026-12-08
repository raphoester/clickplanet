package log_rule_set_plays

import (
	"context"
	"log/slog"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/usecases/play_schedule_usecase"
)

func New(inner play_schedule_usecase.Commands, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

// Logged says at Warn each module that plays its own default for the schedule's set, which it keeps none of.
type Logged struct {
	inner  play_schedule_usecase.Commands
	logger *slog.Logger
}

var _ play_schedule_usecase.Commands = (*Logged)(nil)

func (l *Logged) Play(ctx context.Context, turn schedule.Turn, decidedAt time.Time) (schedule.Defaults, error) {
	defaults, err := l.inner.Play(ctx, turn, decidedAt)
	l.log(turn, defaults)
	return defaults, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}

func (l *Logged) PlayAntibot(ctx context.Context, turn schedule.Turn, decidedAt time.Time) (schedule.Defaults, error) {
	defaults, err := l.inner.PlayAntibot(ctx, turn, decidedAt)
	l.log(turn, defaults)
	return defaults, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}

func (l *Logged) log(turn schedule.Turn, defaults schedule.Defaults) {
	if len(defaults) == 0 {
		return
	}
	l.logger.Warn("modules play their default for the schedule's set", slog.String("set", string(turn.TakeSnapshot().Set)),
		slog.Any("modules", []string(defaults)))
}
