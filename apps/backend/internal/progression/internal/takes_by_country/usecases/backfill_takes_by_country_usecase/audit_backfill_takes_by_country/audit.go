package audit_backfill_takes_by_country

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country/usecases/backfill_takes_by_country_usecase"
)

func New(inner backfill_takes_by_country_usecase.Executor, logger *slog.Logger) *Audited {
	return &Audited{inner: inner, logger: logger}
}

type Audited struct {
	inner  backfill_takes_by_country_usecase.Executor
	logger *slog.Logger
}

var _ backfill_takes_by_country_usecase.Executor = (*Audited)(nil)

func (a *Audited) Execute(ctx context.Context, dryRun bool) (backfill_takes_by_country_usecase.Backfilled, error) {
	backfilled, err := a.inner.Execute(ctx, dryRun)
	attrs := []any{
		slog.Bool("dry_run", dryRun), slog.Int("accounts", backfilled.Accounts),
		slog.Int("filled", backfilled.Filled), slog.Int("skipped", backfilled.Skipped),
	}
	if err != nil {
		a.logger.Warn("admin takes by country backfill failed", append(attrs, slog.Any("error", err))...)
		return backfilled, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	a.logger.Warn("admin takes by country backfill", attrs...)
	return backfilled, nil
}
