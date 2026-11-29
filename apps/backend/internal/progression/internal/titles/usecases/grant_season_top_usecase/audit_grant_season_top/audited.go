package audit_grant_season_top

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/grant_season_top_usecase"
)

func New(inner grant_season_top_usecase.Executor, logger *slog.Logger) *Audited {
	return &Audited{inner: inner, logger: logger}
}

type Audited struct {
	inner  grant_season_top_usecase.Executor
	logger *slog.Logger
}

var _ grant_season_top_usecase.Executor = (*Audited)(nil)

func (a *Audited) Execute(ctx context.Context, in grant_season_top_usecase.In) (grant_season_top_usecase.Granted, error) {
	granted, err := a.inner.Execute(ctx, in)

	attrs := []any{
		slog.String("account_id", in.Account.String()), slog.Uint64("season", uint64(in.Season)),
		slog.Uint64("place", uint64(in.Place)), slog.Bool("dry_run", in.DryRun),
	}
	if err != nil {
		a.logger.Warn("admin season top grant failed", append(attrs, slog.Any("error", err))...)
		return granted, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	a.logger.Warn("admin season top grant", append(attrs,
		slog.String("title", string(granted.Title.Title().ID())), slog.Bool("granted", granted.Granted))...)
	return granted, nil
}
