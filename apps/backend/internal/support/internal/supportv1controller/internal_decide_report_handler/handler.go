package internal_decide_report_handler

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/decisions/usecases/decide_report_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/reports"
)

type UseCase interface {
	Execute(ctx context.Context, in decide_report_usecase.In) (time.Time, error)
}

func New(useCase UseCase) DecideReportHandler {
	return DecideReportHandler{useCase: useCase}
}

// Another module's decision of a report, kept once under the report's id.
type DecideReportHandler struct {
	useCase UseCase
}

var outcomes = map[supportv1.ReportOutcome]decisions.Outcome{
	supportv1.ReportOutcome_REPORT_OUTCOME_ACTED:     decisions.OutcomeActed,
	supportv1.ReportOutcome_REPORT_OUTCOME_DISMISSED: decisions.OutcomeDismissed,
}

func (h DecideReportHandler) DecideReport(
	ctx context.Context,
	req *connect.Request[supportv1.InternalDecideReportRequest],
) (*connect.Response[supportv1.InternalDecideReportResponse], error) {
	report, err := reports.ReportIDOf(req.Msg.GetReportId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	_, err = h.useCase.Execute(ctx, decide_report_usecase.In{
		DecisionID: decisions.DecisionID(req.Msg.GetDecisionId()), Report: report, Outcome: outcomes[req.Msg.GetOutcome()], Comment: req.Msg.GetComment(), Once: true,
	})
	switch {
	case err == nil, errors.Is(err, decisions.ErrDecidedAlready):
		return connect.NewResponse(&supportv1.InternalDecideReportResponse{}), nil
	case errors.Is(err, decisions.ErrUnknownOutcome), errors.Is(err, notes.ErrInvalidText):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	// NotFound would read to the caller as no answer, and be tried again for a report that never comes back.
	case errors.Is(err, decisions.ErrUnknownReport):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}
