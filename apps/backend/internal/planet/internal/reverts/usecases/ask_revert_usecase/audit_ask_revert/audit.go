package audit_ask_revert

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/ask_revert_usecase"
)

func New(inner ask_revert_usecase.Executor, logger *slog.Logger) *Audited {
	return &Audited{inner: inner, logger: logger}
}

type Audited struct {
	inner  ask_revert_usecase.Executor
	logger *slog.Logger
}

var _ ask_revert_usecase.Executor = (*Audited)(nil)

func (a *Audited) Execute(ctx context.Context, in ask_revert_usecase.In) (reverts.Revert, error) {
	revert, err := a.inner.Execute(ctx, in)
	kept := revert.TakeSnapshot()
	attrs := []any{
		slog.String("asked", in.Scope), slog.String("askedAccount", in.Account), slog.Bool("dryRun", in.DryRun),
		slog.String("operator", in.By.Account().String()), slog.String("client", in.By.Client()),
	}
	if err != nil {
		a.logger.Warn("admin player revert refused", append(attrs, slog.Any("error", err))...)
		return revert, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	a.logger.Warn("admin player revert asked", append(attrs, slog.String("revert", kept.ID.String()),
		slog.String("scope", kept.Caller.Scope), slog.String("account", kept.Caller.Account))...)
	return revert, nil
}
