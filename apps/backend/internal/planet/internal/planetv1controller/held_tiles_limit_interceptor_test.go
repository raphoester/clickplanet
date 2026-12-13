package planetv1controller

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func heldTilesCall(t *testing.T, interceptor connect.Interceptor, account string, procedure string) error {
	t.Helper()

	next := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		return connect.NewResponse(&planetv1.GetHeldTilesResponse{}), nil
	})
	ctx := cpctx.AddAccountToContext(t.Context(), account)

	_, err := interceptor.WrapUnary(next)(ctx, fakeRequest{spec: connect.Spec{Procedure: procedure}})
	return err
}

func heldTilesLimiter(clock cptime.Clock) *cpratelimit.Limiter {
	return cpratelimit.New("held-tiles-limiter", cpratelimit.Config{PerSecond: 1, Burst: 1}, clock)
}

func TestAnAccountReadsItsHeldTilesOnceASecond(t *testing.T) {
	clock := cptime.NewFixedClock(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC))
	interceptor := NewHeldTilesLimitInterceptor(heldTilesLimiter(clock))
	procedure := planetv1connect.ClickServiceGetHeldTilesProcedure

	require.NoError(t, heldTilesCall(t, interceptor, "a", procedure))

	err := heldTilesCall(t, interceptor, "a", procedure)
	require.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
	require.ErrorIs(t, err, ErrTooManyHeldTilesReads)

	clock.Advance(time.Second)
	assert.NoError(t, heldTilesCall(t, interceptor, "a", procedure))
}

func TestEachAccountHasItsOwnHeldTilesBucket(t *testing.T) {
	interceptor := NewHeldTilesLimitInterceptor(heldTilesLimiter(cptime.NewFixedClock(time.Now())))
	procedure := planetv1connect.ClickServiceGetHeldTilesProcedure

	require.NoError(t, heldTilesCall(t, interceptor, "a", procedure))
	assert.NoError(t, heldTilesCall(t, interceptor, "b", procedure))
}

func TestTheHeldTilesLimitSpendsNothingOnOtherCalls(t *testing.T) {
	interceptor := NewHeldTilesLimitInterceptor(heldTilesLimiter(cptime.NewFixedClock(time.Now())))

	for range 3 {
		require.NoError(t, heldTilesCall(t, interceptor, "a", planetv1connect.ClickServiceGetHoldingsProcedure))
	}
	assert.NoError(t, heldTilesCall(t, interceptor, "a", planetv1connect.ClickServiceGetHeldTilesProcedure))
}
