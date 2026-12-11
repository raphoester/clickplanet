package rpc_support_reports

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

type Support interface {
	GetReport(
		ctx context.Context, req *connect.Request[supportv1.GetReportRequest],
	) (*connect.Response[supportv1.GetReportResponse], error)
	DecideReport(context.Context, *connect.Request[supportv1.InternalDecideReportRequest],
	) (*connect.Response[supportv1.InternalDecideReportResponse], error)
}

func New(support Support) Reports {
	return Reports{support: support}
}

// The reports support still keeps, in the chat's words.
type Reports struct {
	support Support
}

func (r Reports) Report(ctx context.Context, id judgements.ReportID) (judgements.Report, error) {
	response, err := r.support.GetReport(ctx, connect.NewRequest(&supportv1.GetReportRequest{ReportId: id.String()}))
	if connect.CodeOf(err) == connect.CodeNotFound {
		return judgements.Report{}, fmt.Errorf("%w: %s", judgements.ErrReportGone, id)
	}
	if err != nil {
		return judgements.Report{}, fmt.Errorf("failed to ask support for the report %s: %w", id, err)
	}
	report := response.Msg
	return judgements.Report{
		ID:       id,
		Reporter: messages.AccountIDOf(report.GetReporterAccountId()),
		Reported: messages.AccountIDOf(report.GetReportedAccountId()),
		Reason:   judgements.ReasonOf(report.GetReason()),
		Text:     report.GetText(),
		Message:  messages.MessageID(report.GetMessageId()),
		At:       report.GetReportedAt().AsTime(),
	}, nil
}

var outcomes = map[judgements.Verdict]supportv1.ReportOutcome{
	judgements.Acted:     supportv1.ReportOutcome_REPORT_OUTCOME_ACTED,
	judgements.Dismissed: supportv1.ReportOutcome_REPORT_OUTCOME_DISMISSED,
}

func (r Reports) Close(ctx context.Context, closing judgements.Closing) error {
	_, err := r.support.DecideReport(ctx, connect.NewRequest(&supportv1.InternalDecideReportRequest{
		ReportId: closing.Report.String(), Outcome: outcomes[closing.Verdict], Comment: closing.Comment,
	}))
	if code := connect.CodeOf(err); code == connect.CodeInvalidArgument || code == connect.CodeFailedPrecondition {
		return fmt.Errorf("%w: %w", judgements.ErrUnclosable, err)
	}
	if err != nil {
		return fmt.Errorf("support did not close report %s: %w", closing.Report, err)
	}
	return nil
}
