package log_freeze_case

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_case_usecase"
)

func New(inner freeze_case_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  freeze_case_usecase.Executor
	logger *slog.Logger
}

var _ freeze_case_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context, in freeze_case_usecase.In) (freeze_case_usecase.Out, error) {
	out, err := l.inner.Execute(ctx, in)
	attrs := []any{
		slog.String("report", in.Report.ID.String()), slog.String("capture", string(in.Capture)),
		slog.String("outcome", string(out.Outcome)), slog.Int("accounts", out.Accounts), slog.Int("takes", out.Takes),
	}
	switch {
	case err != nil:
		l.logger.Error("failed to freeze a cheating report's evidence", append(attrs, slog.Any("error", err))...)
	case out.Outcome == freeze_case_usecase.OverCap:
		l.logger.Warn("a cheating report's evidence is not frozen: the hourly cap is reached", attrs...)
	case out.Outcome == freeze_case_usecase.TooLate:
		l.logger.Warn("a cheating report's evidence is not frozen: told too late, it is the backfill's", attrs...)
	default:
		l.logger.Info("cheating report's evidence", attrs...)
	}
	return out, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
