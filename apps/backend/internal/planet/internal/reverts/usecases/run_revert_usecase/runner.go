package run_revert_usecase

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
)

type Runner struct {
	interval time.Duration
	executor Executor
}

func NewRunner(interval time.Duration, executor Executor) *Runner {
	return &Runner{interval: interval, executor: executor}
}

func (r *Runner) Name() string { return "planet-reverts" }

// Run runs one revert after the other while some wait, then looks again each interval.
func (r *Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	defer r.drain(ctx)
	for ctx.Err() == nil {
		_, ran, err := r.executor.Execute(ctx)
		if ran && err == nil {
			continue
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}

// A canceled claim can have committed, and the stores' last periodic flush may already have run.
// Retry only unfinished persistence, within a single deadline shared by every attempt.
func (r *Runner) drain(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), endTimeout)
	defer cancel()
	for ctx.Err() == nil {
		result, ran, err := r.executor.Drain(ctx)
		if err == nil || ran && result.TakeSnapshot().State != reverts.Running {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(min(r.interval, time.Second)):
		}
	}
}
