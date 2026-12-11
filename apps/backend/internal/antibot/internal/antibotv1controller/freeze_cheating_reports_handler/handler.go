package freeze_cheating_reports_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_case_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_reports_usecase"
)

func New(useCase freeze_reports_usecase.Executor) FreezeCheatingReportsHandler {
	return FreezeCheatingReportsHandler{useCase: useCase}
}

type FreezeCheatingReportsHandler struct {
	useCase freeze_reports_usecase.Executor
}

var ErrUnknownOutcome = errors.New("an outcome the wire does not know")

func (h FreezeCheatingReportsHandler) FreezeCheatingReports(
	ctx context.Context,
	req *connect.Request[antibotv1.FreezeCheatingReportsRequest],
) (*connect.Response[antibotv1.FreezeCheatingReportsResponse], error) {
	reports := make([]cheating_cases.Report, 0, len(req.Msg.GetReports()))
	for i, given := range req.Msg.GetReports() {
		report, err := cheating_cases.ReportOf(given.GetReportId(), given.GetReporterAccountId(), given.GetReportedAccountId(),
			given.GetText(), given.GetReportedAt())
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("report %d: %w", i, err))
		}
		reports = append(reports, report)
	}

	frozen, err := h.useCase.Execute(ctx, reports, req.Msg.GetDryRun())
	switch {
	case err == nil:
	case errors.Is(err, freeze_reports_usecase.ErrTooManyReports):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}

	answer := &antibotv1.FreezeCheatingReportsResponse{Reports: make([]*antibotv1.FrozenReport, len(frozen))}
	for i, report := range frozen {
		outcome, ok := outcomes[report.Outcome]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownOutcome, report.Outcome)
		}
		answer.Reports[i] = &antibotv1.FrozenReport{
			ReportId: report.Report.String(), Outcome: outcome,
			Accounts: uint32(report.Accounts), //nolint:gosec // a ring's accounts.
			Takes:    uint32(report.Takes),    //nolint:gosec // 72 hours of a ring's takes.
		}
	}
	return connect.NewResponse(answer), nil
}

// A backfill is never capped, nor too late.
var outcomes = map[freeze_case_usecase.Outcome]antibotv1.FreezeOutcome{
	freeze_case_usecase.Frozen:        antibotv1.FreezeOutcome_FREEZE_OUTCOME_FROZEN,
	freeze_case_usecase.AlreadyFrozen: antibotv1.FreezeOutcome_FREEZE_OUTCOME_ALREADY_FROZEN,
	freeze_case_usecase.WouldFreeze:   antibotv1.FreezeOutcome_FREEZE_OUTCOME_WOULD_FREEZE,
}
