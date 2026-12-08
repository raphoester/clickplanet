package finish_arena_usecase

import (
	"context"
	"time"
)

type Runner struct {
	knocked  <-chan struct{}
	interval time.Duration
	executor Executor
}

// NewRunner asks whether the arena finished as soon as a take knocks a flag out, and each interval all the same, for a
// failure the signal no longer says.
func NewRunner(knocked <-chan struct{}, interval time.Duration, executor Executor) *Runner {
	return &Runner{knocked: knocked, interval: interval, executor: executor}
}

func (r *Runner) Name() string { return "planet-arena-finish" }

func (r *Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-r.knocked:
			_, _, _ = r.executor.Execute(ctx)
		case <-ticker.C:
			_, _, _ = r.executor.Execute(ctx)
		case <-ctx.Done():
			return
		}
	}
}
