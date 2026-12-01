package run_round_usecase

import (
	"context"
	"log/slog"
	"time"
)

type Executor interface {
	Execute(ctx context.Context) error
}

func NewRunner(interval time.Duration, round Executor, logger *slog.Logger) *Runner {
	return &Runner{interval: interval, round: round, logger: logger}
}

// A round every interval, the first one at once: the deploy mails the backlog at its first round.
type Runner struct {
	interval time.Duration
	round    Executor
	logger   *slog.Logger
}

func (r *Runner) Name() string { return "promo-mails" }

func (r *Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		if err := r.round.Execute(ctx); err != nil && ctx.Err() == nil {
			r.logger.ErrorContext(ctx, "a round of the marketing mails failed", slog.Any("error", err))
		}

		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}
