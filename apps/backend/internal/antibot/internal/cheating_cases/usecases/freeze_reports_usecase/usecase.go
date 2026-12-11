package freeze_reports_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_case_usecase"
)

// One call of the operator reads planet's memory once per report, one after the other.
const MaxReports = 100

var ErrTooManyReports = fmt.Errorf("more than %d reports at once", MaxReports)

type Freezer interface {
	Execute(ctx context.Context, in freeze_case_usecase.In) (freeze_case_usecase.Out, error)
}

type Frozen struct {
	Report cheating_cases.ReportID
	freeze_case_usecase.Out
}

type Executor interface {
	Execute(ctx context.Context, reports []cheating_cases.Report, dryRun bool) ([]Frozen, error)
}

func New(freezer Freezer) *UseCase {
	return &UseCase{freezer: freezer}
}

type UseCase struct {
	freezer Freezer
}

var _ Executor = (*UseCase)(nil)

// What was frozen before a failure stays frozen, and a run again skips it.
func (u *UseCase) Execute(ctx context.Context, reports []cheating_cases.Report, dryRun bool) ([]Frozen, error) {
	if len(reports) > MaxReports {
		return nil, ErrTooManyReports
	}
	frozen := make([]Frozen, 0, len(reports))
	for _, report := range reports {
		out, err := u.freezer.Execute(ctx, freeze_case_usecase.In{Report: report, Capture: cheating_cases.Backfill, DryRun: dryRun})
		if err != nil {
			return frozen, errors.Join(fmt.Errorf("failed to freeze report %s", report.ID), err)
		}
		frozen = append(frozen, Frozen{Report: report.ID, Out: out})
	}
	return frozen, nil
}
