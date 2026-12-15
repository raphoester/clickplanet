package advance_clashes_usecase

import (
	"context"
	"time"
)

// Copied from the gamemaster's play_plan_usecase runner: a step a tick, until the process stops.
type Runner struct {
	interval time.Duration
	executor Executor
}

func NewRunner(interval time.Duration, executor Executor) *Runner {
	return &Runner{interval: interval, executor: executor}
}

func (r *Runner) Name() string { return "clashes-reconciler" }

func (r *Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		_ = r.executor.Execute(ctx)
		select {
		case <-ticker.C:
		case <-ctx.Done():
			_ = r.executor.Execute(ctx) // waits for the steps still running.
			return
		}
	}
}
