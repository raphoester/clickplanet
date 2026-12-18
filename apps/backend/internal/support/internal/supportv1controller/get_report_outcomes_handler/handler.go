package get_report_outcomes_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	"github.com/lib/pq"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/reports"
)

type GetReportOutcomesHandler struct{ DB cppg.Conn }

func (h GetReportOutcomesHandler) GetReportOutcomes(ctx context.Context, req *connect.Request[v1.GetReportOutcomesRequest]) (*connect.Response[v1.GetReportOutcomesResponse], error) {
	ids := req.Msg.GetReportIds()
	if len(ids) > 100 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("at most 100 reports"))
	}
	for _, id := range ids {
		if _, err := reports.ReportIDOf(id); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
	}
	rows, err := h.DB.On(ctx).QueryContext(ctx, `SELECT report_id,outcome::text FROM report_decisions
 WHERE report_id=ANY($1) AND comment NOT LIKE 'Claude judge:%'`, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("read report decisions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	outcomes := map[string]v1.ReportOutcome{}
	for rows.Next() {
		var id, outcome string
		if err := rows.Scan(&id, &outcome); err != nil {
			return nil, fmt.Errorf("read a report decision: %w", err)
		}
		switch outcome {
		case "acted":
			outcomes[id] = v1.ReportOutcome_REPORT_OUTCOME_ACTED
		case "dismissed":
			outcomes[id] = v1.ReportOutcome_REPORT_OUTCOME_DISMISSED
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read decisions: %w", err)
	}
	return connect.NewResponse(&v1.GetReportOutcomesResponse{Outcomes: outcomes}), nil
}
