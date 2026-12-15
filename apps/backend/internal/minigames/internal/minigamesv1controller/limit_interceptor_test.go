package minigamesv1controller_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type procedureConn struct {
	connect.StreamingHandlerConn
	spec connect.Spec
}

func (c procedureConn) Spec() connect.Spec {
	return c.spec
}

func open(ctx context.Context, interceptor connect.Interceptor, procedure string) error {
	next := connect.StreamingHandlerFunc(func(context.Context, connect.StreamingHandlerConn) error { return nil })
	return interceptor.WrapStreamingHandler(next)(ctx, procedureConn{spec: connect.Spec{Procedure: procedure}})
}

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
	interceptor := minigamesv1controller.NewLimitInterceptor(limiterOf(2), limiterOf(1), limiterOf(1))
	ada := cpctx.AddAccountToContext(t.Context(), "ada")
	bob := cpctx.AddAccountToContext(t.Context(), "bob")

	require.NoError(t, call(ada, interceptor, minigamesv1connect.MinigameServiceSendInputsProcedure))
	require.NoError(t, call(ada, interceptor, minigamesv1connect.MinigameServiceSendInputsProcedure))
	err := call(ada, interceptor, minigamesv1connect.MinigameServiceSendInputsProcedure)

	assert.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
	assert.ErrorIs(t, err, minigamesv1controller.ErrTooManyInputs)
	assert.NoError(t, call(bob, interceptor, minigamesv1connect.MinigameServiceSendInputsProcedure))
}

func TestAllGamesShareOneAllowanceOfInputs(t *testing.T) {
	interceptor := minigamesv1controller.NewLimitInterceptor(limiterOf(1), limiterOf(1), limiterOf(1))
	ada := cpctx.AddAccountToContext(t.Context(), "ada")

	require.NoError(t, call(ada, interceptor, minigamesv1connect.MinigameServiceSendInputsProcedure))
	for _, procedure := range []string{
		minigamesv1connect.MinigameServiceSendLoopInputsProcedure,
		minigamesv1connect.MinigameServiceSendFlagInputsProcedure,
	} {
		err := call(ada, interceptor, procedure)
		assert.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
		assert.ErrorIs(t, err, minigamesv1controller.ErrTooManyInputs)
	}
}

func TestJoinAndLeaveShareTheSeatsAllowanceAndSpendNoInputs(t *testing.T) {
	interceptor := minigamesv1controller.NewLimitInterceptor(limiterOf(1), limiterOf(1), limiterOf(1))
	ada := cpctx.AddAccountToContext(t.Context(), "ada")

	require.NoError(t, call(ada, interceptor, minigamesv1connect.MinigameServiceJoinPracticeProcedure))
	err := call(ada, interceptor, minigamesv1connect.MinigameServiceLeavePracticeProcedure)

	assert.ErrorIs(t, err, minigamesv1controller.ErrTooManySeats)
	assert.NoError(t, call(ada, interceptor, minigamesv1connect.MinigameServiceSendInputsProcedure))
}

func TestTheStreamIsNotLimited(t *testing.T) {
	interceptor := minigamesv1controller.NewLimitInterceptor(limiterOf(1), limiterOf(1), limiterOf(1))
	ada := cpctx.AddAccountToContext(t.Context(), "ada")

	for range 3 {
		require.NoError(t, call(ada, interceptor, minigamesv1connect.MinigameServiceListenForEventsProcedure))
	}
}

func TestTheListenStreamIsNotLimited(t *testing.T) {
	interceptor := minigamesv1controller.NewLimitInterceptor(limiterOf(1), limiterOf(1), limiterOf(1))
	ada := cpctx.AddAccountToContext(t.Context(), "ada")

	for range 3 {
		require.NoError(t, open(ada, interceptor, minigamesv1connect.MinigameServiceListenForEventsProcedure))
	}
}

func TestEachAccountHasItsOwnAllowanceOfWatches(t *testing.T) {
	interceptor := minigamesv1controller.NewLimitInterceptor(limiterOf(1), limiterOf(1), limiterOf(2))
	ada := cpctx.AddAccountToContext(cpctx.AddIPToContext(t.Context(), "203.0.113.1"), "ada")
	bob := cpctx.AddAccountToContext(cpctx.AddIPToContext(t.Context(), "203.0.113.2"), "bob")

	require.NoError(t, open(ada, interceptor, minigamesv1connect.MinigameServiceWatchMatchProcedure))
	require.NoError(t, open(ada, interceptor, minigamesv1connect.MinigameServiceWatchMatchProcedure))
	err := open(ada, interceptor, minigamesv1connect.MinigameServiceWatchMatchProcedure)

	assert.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
	assert.ErrorIs(t, err, minigamesv1controller.ErrTooManyWatches)
	assert.NoError(t, open(bob, interceptor, minigamesv1connect.MinigameServiceWatchMatchProcedure))
}

func TestOneAddressSharesItsAllowanceOfWatchesAcrossAccounts(t *testing.T) {
	interceptor := minigamesv1controller.NewLimitInterceptor(limiterOf(1), limiterOf(1), limiterOf(2))
	at := cpctx.AddIPToContext(t.Context(), "2001:db8::1")
	ada := cpctx.AddAccountToContext(at, "ada")
	bob := cpctx.AddAccountToContext(cpctx.AddIPToContext(t.Context(), "2001:db8::2"), "bob")

	require.NoError(t, open(ada, interceptor, minigamesv1connect.MinigameServiceWatchMatchProcedure))
	require.NoError(t, open(at, interceptor, minigamesv1connect.MinigameServiceWatchMatchProcedure))
	err := open(bob, interceptor, minigamesv1connect.MinigameServiceWatchMatchProcedure)

	assert.ErrorIs(t, err, minigamesv1controller.ErrTooManyWatches, "the same /64")
}

func TestFlagInputsPassThroughTheSessionCheck(t *testing.T) {
	interceptor := minigamesv1controller.NewSessionInterceptor(nil, cptime.SystemClock{}, prometheus.NewRegistry())

	err := call(t.Context(), interceptor, minigamesv1connect.MinigameServiceSendFlagInputsProcedure)

	require.ErrorIs(t, err, minigamesv1controller.ErrNoSession)
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
}
