package list_tasks_handler

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type ListTasksHandler struct{ DB cppg.Conn }

func (h ListTasksHandler) ListTasks(ctx context.Context, _ *connect.Request[v1.ListTasksRequest]) (*connect.Response[v1.ListTasksResponse], error) {
	rows, err := h.DB.On(ctx).QueryContext(ctx, "SELECT task,count(*),count(marked_at),max(answered_at),sum(dollars) FROM decisions GROUP BY task ORDER BY task")
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := &v1.ListTasksResponse{}
	for rows.Next() {
		var task v1.TaskStats
		var last time.Time
		if err := rows.Scan(&task.TaskName, &task.Decisions, &task.MarkedWrong, &last, &task.Dollars); err != nil {
			return nil, fmt.Errorf("read task: %w", err)
		}
		task.LastDecisionAt = timestamppb.New(last)
		out.Tasks = append(out.Tasks, &task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read tasks: %w", err)
	}
	return connect.NewResponse(out), nil
}
