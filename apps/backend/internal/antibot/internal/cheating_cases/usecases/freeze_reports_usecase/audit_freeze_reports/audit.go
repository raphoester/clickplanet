package audit_freeze_reports

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_case_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_reports_usecase"
)

func New(inner freeze_reports_usecase.Executor, logger *slog.Logger) *Audited {
	return &Audited{inner: inner, logger: logger}
}

type Audited struct {
	inner  freeze_reports_usecase.Executor
	logger *slog.Logger
}

var _ freeze_reports_usecase.Executor = (*Audited)(nil)

func (a *Audited) Execute(
	ctx context.Context, reports []cheating_cases.Report, dryRun bool,
) ([]freeze_reports_usecase.Frozen, error) {
	frozen, err := a.inner.Execute(ctx, reports, dryRun)
	counts := map[freeze_case_usecase.Outcome]int{}
	for _, report := range frozen {
		counts[report.Outcome]++
	}
	attrs := []any{
		slog.Bool("dry_run", dryRun), slog.Int("reports", len(reports)),
		slog.Int("frozen", counts[freeze_case_usecase.Frozen]),
		slog.Int("already_frozen", counts[freeze_case_usecase.AlreadyFrozen]),
		slog.Int("would_freeze", counts[freeze_case_usecase.WouldFreeze]),
	}
	if err != nil {
		a.logger.Warn("admin cheating reports freeze failed", append(attrs, slog.Any("error", err))...)
		return frozen, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	a.logger.Warn("admin cheating reports freeze", attrs...)
	return frozen, nil
}
