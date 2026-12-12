package audit_run_revert

import (
	"context"
	"log/slog"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/run_revert_usecase"
)

func New(inner run_revert_usecase.Executor, logger *slog.Logger) *Audited {
	return &Audited{inner: inner, logger: logger}
}

type Audited struct {
	inner  run_revert_usecase.Executor
	logger *slog.Logger
}

var _ run_revert_usecase.Executor = (*Audited)(nil)

func (a *Audited) Execute(ctx context.Context) (reverts.Revert, bool, error) {
	return a.audit(ctx, a.inner.Execute)
}

func (a *Audited) Drain(ctx context.Context) (reverts.Revert, bool, error) {
	return a.audit(ctx, a.inner.Drain)
}

func (a *Audited) audit(ctx context.Context, run func(context.Context) (reverts.Revert, bool, error)) (reverts.Revert, bool, error) {
	started := time.Now()
	revert, ran, err := run(ctx)
	if !ran {
		if err != nil {
			a.logger.Error("failed to take the next admin player revert", slog.Any("error", err))
		}
		return revert, ran, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}

	kept := revert.TakeSnapshot()
	attrs := []any{
		slog.String("revert", kept.ID.String()), slog.String("scope", kept.Caller.Scope),
		slog.String("account", kept.Caller.Account), slog.Bool("dryRun", kept.DryRun),
		slog.String("operator", kept.By.Account().String()), slog.String("client", kept.By.Client()),
		slog.Int("touched", kept.Counts.Touched), slog.Int("held", kept.Counts.Held),
		slog.Int("restored", kept.Counts.Restored), slog.Int("shields", kept.Counts.Shields),
		slog.Duration("took", time.Since(started)),
	}
	if err != nil {
		attrs = append(attrs, slog.Any("error", err))
	}
	switch kept.State {
	case reverts.Done:
		a.logger.Warn("admin player revert", attrs...)
	case reverts.Failed:
		a.logger.Warn("admin player revert failed", attrs...)
	case reverts.Waiting:
		a.logger.Warn("admin player revert interrupted", attrs...)
	case reverts.Stopped:
		a.logger.Warn("admin player revert stopped: the server died while it ran", attrs...)
	case reverts.Running:
		a.logger.Error("failed to keep the end of an admin player revert", attrs...)
	}
	return revert, ran, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
