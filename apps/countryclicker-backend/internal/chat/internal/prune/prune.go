// Package prune deletes the chat's messages past the retention, with their reports: ClickPlanet's prune_usecase on a
// runner, once at boot and every interval.
package prune

import (
	"context"
	"log/slog"
	"time"
)

type Store interface {
	DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error)
}

type Runner struct {
	store     Store
	retention time.Duration
	interval  time.Duration
	now       func() time.Time
	logger    *slog.Logger
}

func NewRunner(store Store, retention, interval time.Duration, now func() time.Time, logger *slog.Logger) Runner {
	return Runner{store: store, retention: retention, interval: interval, now: now, logger: logger}
}

func (Runner) Name() string {
	return "chat prune"
}

func (r Runner) Run(ctx context.Context) {
	r.Prune(ctx)
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.Prune(ctx)
		}
	}
}

// Prune deletes what is past the retention now.
func (r Runner) Prune(ctx context.Context) {
	cutoff := r.now().Add(-r.retention)
	deleted, err := r.store.DeleteBefore(ctx, cutoff)
	if err != nil {
		r.logger.Error("failed to prune the chat, retrying next time", slog.Any("error", err))
		return
	}
	r.logger.Info("chat pruned", slog.Int64("messages", deleted), slog.Time("before", cutoff))
}
