package evaluation_handler_test

import (
	"testing"

	"connectrpc.com/connect"
	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/evaluation_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/stretchr/testify/require"
)

func TestOnlyAnInteractiveOperatorCanReviewAndOnlyTheConsoleCanBuyARun(t *testing.T) {
	h := evaluation_handler.Admin{}
	operator := cpsession.AccountID{15: 1}
	for _, client := range []string{"", "connected client"} {
		ctx := cpctx.AddOperatorToContext(t.Context(), cpctx.OperatorOf(operator, client))
		_, err := h.StartEvaluationRun(ctx, connect.NewRequest(&v1.StartEvaluationRunRequest{}))
		require.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
		if client != "" {
			_, err = h.ReviewEvaluation(ctx, connect.NewRequest(&v1.ReviewEvaluationRequest{}))
			require.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
		}
	}
	_, err := h.ReviewEvaluation(t.Context(), connect.NewRequest(&v1.ReviewEvaluationRequest{}))
	require.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
}
