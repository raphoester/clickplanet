package rpc_support_reports

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
)

type Support interface {
	DecideReport(context.Context, *connect.Request[supportv1.InternalDecideReportRequest],
	) (*connect.Response[supportv1.InternalDecideReportResponse], error)
}

func New(support Support) Reports {
	return Reports{support: support}
}

type Reports struct {
	support Support
}

var outcomes = map[judgements.Verdict]supportv1.ReportOutcome{
	judgements.Acted:     supportv1.ReportOutcome_REPORT_OUTCOME_ACTED,
	judgements.Dismissed: supportv1.ReportOutcome_REPORT_OUTCOME_DISMISSED,
}

func (r Reports) Close(ctx context.Context, closing judgements.Closing) error {
	_, err := r.support.DecideReport(ctx, connect.NewRequest(&supportv1.InternalDecideReportRequest{
		DecisionId: string(closing.DecisionID), ReportId: closing.Report.String(), Outcome: outcomes[closing.Verdict], Comment: closing.Comment,
	}))
	if code := connect.CodeOf(err); code == connect.CodeInvalidArgument || code == connect.CodeFailedPrecondition {
		return fmt.Errorf("%w: %w", judgements.ErrUnclosable, err)
	}
	if err != nil {
		return fmt.Errorf("support did not close report %s: %w", closing.Report, err)
	}
	return nil
}
