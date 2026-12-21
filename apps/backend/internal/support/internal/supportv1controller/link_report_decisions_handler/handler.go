package link_report_decisions_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/lib/pq"

	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/decisions"
)

type LinkReportDecisionsHandler struct {
	DB cppg.Conn
}

var outcomes = map[supportv1.ReportOutcome]decisions.Outcome{
	supportv1.ReportOutcome_REPORT_OUTCOME_ACTED:     decisions.OutcomeActed,
	supportv1.ReportOutcome_REPORT_OUTCOME_DISMISSED: decisions.OutcomeDismissed,
}

func (h LinkReportDecisionsHandler) LinkReportDecisions(
	ctx context.Context, req *connect.Request[supportv1.LinkReportDecisionsRequest],
) (*connect.Response[supportv1.LinkReportDecisionsResponse], error) {
	links := req.Msg.GetDecisions()
	reports := make([]string, len(links))
	ids := make([]string, len(links))
	verdicts := make([]string, len(links))
	comments := make([]string, len(links))
	for i, link := range links {
		reports[i] = link.GetReportId()
		ids[i] = link.GetDecisionId()
		verdicts[i] = string(outcomes[link.GetOutcome()])
		comments[i] = link.GetComment()
	}
	_, err := h.DB.On(ctx).ExecContext(ctx, `
		UPDATE report_decisions r SET decision_id = d.id
		FROM unnest($1::uuid[], $2::text[], $3::text[], $4::text[]) d(report_id, id, verdict, comment)
		WHERE r.report_id = d.report_id AND r.decision_id = ''
		  AND r.outcome::text = d.verdict AND r.comment = d.comment
		`, pq.Array(reports), pq.Array(ids), pq.Array(verdicts), pq.Array(comments))
	if err != nil {
		return nil, fmt.Errorf("link report decisions: %w", err)
	}
	return connect.NewResponse(&supportv1.LinkReportDecisionsResponse{}), nil
}
