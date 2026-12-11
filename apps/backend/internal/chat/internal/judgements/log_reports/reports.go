package log_reports

import (
	"context"
	"errors"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
)

type Reports interface {
	Close(ctx context.Context, closing judgements.Closing) error
}

func New(inner Reports, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  Reports
	logger *slog.Logger
}

var _ Reports = (*Logged)(nil)

// Only a refusal for good: the subscriber acks it, and log_subscriber logs every other failure.
func (l *Logged) Close(ctx context.Context, closing judgements.Closing) error {
	err := l.inner.Close(ctx, closing)
	if errors.Is(err, judgements.ErrUnclosable) {
		l.logger.Warn("support refused to close a report the judge closed",
			slog.String("report", closing.Report.String()),
			slog.String("verdict", closing.Verdict.String()),
			slog.Any("error", err),
		)
	}
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
