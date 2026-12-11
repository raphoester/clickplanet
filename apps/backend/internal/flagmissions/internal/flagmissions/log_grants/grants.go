package log_grants

import (
	"context"
	"errors"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
)

type Grants interface {
	Grant(ctx context.Context, grant flagmissions.Grant) error
}

func New(inner Grants, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  Grants
	logger *slog.Logger
}

var _ Grants = (*Logged)(nil)

func (l *Logged) Grant(ctx context.Context, grant flagmissions.Grant) error {
	err := l.inner.Grant(ctx, grant)
	if errors.Is(err, flagmissions.ErrRefused) {
		l.logger.Error("scoring refused a flag mission's points for good",
			slog.String("mission", grant.Mission.String()), slog.String("flag", grant.Flag),
			slog.Any("points", grant.Points), slog.Time("at", grant.At), slog.Any("error", err))
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
