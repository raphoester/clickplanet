package log_arbitrate

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/arbitrate_usecase"
)

func New(inner arbitrate_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  arbitrate_usecase.Executor
	logger *slog.Logger
}

func (l *Logged) Execute(ctx context.Context, asked decisions.Question) (arbitrate_usecase.Out, error) {
	out, err := l.inner.Execute(ctx, asked)
	attributes := []any{slog.String("task", string(asked.Task)), slog.String("subject", string(asked.Subject))}
	if err != nil {
		l.logger.Warn("model not asked", append(attributes, slog.Any("error", err))...)
		return out, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	l.logger.Info("model asked", append(attributes,
		slog.String("decision", out.Decision.ID.String()), slog.String("model", out.Decision.Model),
		slog.String("stopReason", out.Decision.StopReason), slog.Int64("inputTokens", out.Decision.Usage.Input),
		slog.Int64("cacheWriteTokens", out.Decision.Usage.CacheWrite), slog.Int64("cacheReadTokens", out.Decision.Usage.CacheRead),
		slog.Int64("outputTokens", out.Decision.Usage.Output), slog.Float64("dollars", out.Decision.Dollars))...)
	return out, nil
}
