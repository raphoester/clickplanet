package minigamesv1controller_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type procedureRequest struct {
	connect.AnyRequest
	spec connect.Spec
}

func (r procedureRequest) Spec() connect.Spec {
	return r.spec
}

func call(ctx context.Context, interceptor connect.Interceptor, procedure string) error {
	next := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		return connect.NewResponse(&minigamesv1.SendInputsResponse{}), nil
	})
	inner := connect.NewRequest(&minigamesv1.SendInputsRequest{})
	_, err := interceptor.WrapUnary(next)(ctx, procedureRequest{AnyRequest: inner, spec: connect.Spec{Procedure: procedure}})
	return err
}

func limiterOf(burst int) *cpratelimit.Limiter {
	return cpratelimit.New("test", cpratelimit.Config{PerSecond: 1, Burst: burst},
		cptime.NewFixedClock(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)))
}

func TestEachAccountHasItsOwnAllowanceOfInputs(t *testing.T) {
	interceptor := minigamesv1controller.NewLimitInterceptor(limiterOf(2), limiterOf(1))
	ada := cpctx.AddAccountToContext(t.Context(), "ada")
	bob := cpctx.AddAccountToContext(t.Context(), "bob")

	require.NoError(t, call(ada, interceptor, minigamesv1connect.MinigameServiceSendInputsProcedure))
	require.NoError(t, call(ada, interceptor, minigamesv1connect.MinigameServiceSendInputsProcedure))
	err := call(ada, interceptor, minigamesv1connect.MinigameServiceSendInputsProcedure)

	assert.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
	assert.ErrorIs(t, err, minigamesv1controller.ErrTooManyInputs)
	assert.NoError(t, call(bob, interceptor, minigamesv1connect.MinigameServiceSendInputsProcedure))
}

func TestJoinAndLeaveShareTheSeatsAllowanceAndSpendNoInputs(t *testing.T) {
	interceptor := minigamesv1controller.NewLimitInterceptor(limiterOf(1), limiterOf(1))
	ada := cpctx.AddAccountToContext(t.Context(), "ada")

	require.NoError(t, call(ada, interceptor, minigamesv1connect.MinigameServiceJoinPracticeProcedure))
	err := call(ada, interceptor, minigamesv1connect.MinigameServiceLeavePracticeProcedure)

	assert.ErrorIs(t, err, minigamesv1controller.ErrTooManySeats)
	assert.NoError(t, call(ada, interceptor, minigamesv1connect.MinigameServiceSendInputsProcedure))
}

func TestTheStreamIsNotLimited(t *testing.T) {
	interceptor := minigamesv1controller.NewLimitInterceptor(limiterOf(1), limiterOf(1))
	ada := cpctx.AddAccountToContext(t.Context(), "ada")

	for range 3 {
		require.NoError(t, call(ada, interceptor, minigamesv1connect.MinigameServiceListenForEventsProcedure))
	}
}
