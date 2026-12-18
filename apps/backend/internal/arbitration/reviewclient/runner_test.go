package reviewclient_test

import (
	"context"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/reviewclient"
)

type client struct{ calls int }

func (c *client) SyncEvaluations(_ context.Context, r *connect.Request[v1.SyncEvaluationsRequest]) (*connect.Response[v1.SyncEvaluationsResponse], error) {
	c.calls++
	if c.calls == 1 {
		return connect.NewResponse(&v1.SyncEvaluationsResponse{Answers: []*v1.ToProject{{AttemptId: "trial", Answer: "answer"}}}), nil
	}
	if len(r.Msg.GetProjections()) != 1 || r.Msg.GetProjections()[0].GetReason() != strings.Repeat("é", 500) {
		return nil, connect.NewError(connect.CodeInvalidArgument, context.Canceled)
	}
	return connect.NewResponse(&v1.SyncEvaluationsResponse{}), nil
}

func TestAnAnswerOnlyPassIsGradedWithoutWaitingForANewLiveCase(t *testing.T) {
	c := &client{}
	r := reviewclient.Runner{
		Client: c, Task: v1.Task_TASK_CHAT_REPORT,
		Observe: func(context.Context, *v1.SyncEvaluationsResponse) ([]*v1.Observation, error) {
			return []*v1.Observation{}, nil
		},
		Project: func(trial *v1.ToProject) (v1.Decision, string) {
			require.Equal(t, "answer", trial.GetAnswer())
			return v1.Decision_DECISION_DISMISS, "\x00" + strings.Repeat("é", 600)
		},
	}
	busy, err := r.Sync(t.Context())
	require.NoError(t, err)
	require.True(t, busy)
	require.Equal(t, 2, c.calls)
}
