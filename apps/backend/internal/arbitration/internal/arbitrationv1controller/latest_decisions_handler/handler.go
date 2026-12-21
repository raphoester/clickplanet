package latest_decisions_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/lib/pq"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type LatestDecisionsHandler struct{ DB cppg.Conn }

func (h LatestDecisionsHandler) LatestDecisions(ctx context.Context, req *connect.Request[v1.LatestDecisionsRequest]) (*connect.Response[v1.LatestDecisionsResponse], error) {
	if !decisions.Task(req.Msg.GetTaskName()).Valid() {
		return nil, connect.NewError(connect.CodeInvalidArgument, decisions.ErrUnknownTask)
	}
	rows, err := h.DB.On(ctx).QueryContext(ctx, "SELECT DISTINCT ON (subject) subject,id FROM decisions WHERE task=$1 AND subject=ANY($2) ORDER BY subject,asked_at DESC,id DESC", req.Msg.GetTaskName(), pq.Array(req.Msg.GetSubjects()))
	if err != nil {
		return nil, fmt.Errorf("latest decisions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := &v1.LatestDecisionsResponse{DecisionIds: map[string]string{}}
	for rows.Next() {
		var subject, id string
		if err := rows.Scan(&subject, &id); err != nil {
			return nil, fmt.Errorf("read decision id: %w", err)
		}
		out.DecisionIds[subject] = id
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read ids: %w", err)
	}
	return connect.NewResponse(out), nil
}
