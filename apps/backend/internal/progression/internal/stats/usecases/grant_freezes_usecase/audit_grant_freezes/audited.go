package audit_grant_freezes

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase"
)

func New(inner grant_freezes_usecase.Executor, logger *slog.Logger) *Audited {
	return &Audited{inner: inner, logger: logger}
}

type Audited struct {
	inner  grant_freezes_usecase.Executor
	logger *slog.Logger
}

var _ grant_freezes_usecase.Executor = (*Audited)(nil)

func (a *Audited) Execute(ctx context.Context, in grant_freezes_usecase.In) (grant_freezes_usecase.Granted, error) {
	granted, err := a.inner.Execute(ctx, in)

	attrs := []any{
		slog.String("account_id", in.Account.String()), slog.String("grant_id", string(in.Grant.ID)),
		slog.Uint64("freezes", uint64(in.Grant.Freezes)), slog.Bool("dry_run", in.DryRun),
		slog.Uint64("held_before", uint64(granted.Before.FreezesHeld())),
	}
	if err != nil {
		a.logger.Warn("admin freeze grant failed", append(attrs, slog.Any("error", err))...)
		return granted, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	a.logger.Warn("admin freezes granted", append(attrs, slog.Uint64("held_after", uint64(granted.After.FreezesHeld())))...)
	return granted, nil
}
