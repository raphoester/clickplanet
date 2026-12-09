package funnelv1controller_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	funnelv1 "github.com/raphoester/countryclicker-backend/generated/proto/funnel/v1"
	"github.com/raphoester/countryclicker-backend/generated/proto/funnel/v1/funnelv1connect"
	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/funnelv1controller"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpctx"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
)

type fakeLimiter struct {
	allow bool
	keys  []string
}

func (l *fakeLimiter) Take(key string) (bool, cpratelimit.State) {
	l.keys = append(l.keys, key)
	return l.allow, cpratelimit.State{}
}

type fakeRequest struct {
	connect.AnyRequest

	spec connect.Spec
}

func (r fakeRequest) Spec() connect.Spec {
	return r.spec
}

func run(ctx context.Context, interceptor connect.Interceptor, procedure string) (bool, error) {
	handlerRan := false
	next := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		handlerRan = true
		return connect.NewResponse(&funnelv1.BeatResponse{}), nil
	})

	_, err := interceptor.WrapUnary(next)(ctx, fakeRequest{spec: connect.Spec{Procedure: procedure}})

	return handlerRan, err
}

func TestEachLimiterRefusesItsOwnCallAndNoOther(t *testing.T) {
	procedures := []string{funnelv1connect.FunnelServiceArriveProcedure, funnelv1connect.FunnelServiceBeatProcedure}
	for own, interceptor := range map[string]func(*fakeLimiter) connect.Interceptor{
		funnelv1connect.FunnelServiceArriveProcedure: func(l *fakeLimiter) connect.Interceptor {
			return funnelv1controller.NewArriveRateLimitInterceptor(l)
		},
		funnelv1connect.FunnelServiceBeatProcedure: func(l *fakeLimiter) connect.Interceptor {
			return funnelv1controller.NewBeatRateLimitInterceptor(l)
		},
	} {
		for _, procedure := range procedures {
			t.Run(own+" on "+procedure, func(t *testing.T) {
				limiter := &fakeLimiter{allow: false}
				ctx := cpctx.AddIPToContext(t.Context(), "1.2.3.4")

				ran, err := run(ctx, interceptor(limiter), procedure)

				if procedure != own {
					require.NoError(t, err)
					require.True(t, ran)
					require.Empty(t, limiter.keys, "another call is never offered to the limiter")
					return
				}
				require.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
				require.False(t, ran, "a refused call must not reach the store")
				require.Equal(t, []string{"1.2.3.4"}, limiter.keys)
			})
		}
	}
}

func TestACallUnderItsLimitGoesThrough(t *testing.T) {
	ran, err := run(t.Context(), funnelv1controller.NewBeatRateLimitInterceptor(&fakeLimiter{allow: true}),
		funnelv1connect.FunnelServiceBeatProcedure)

	require.NoError(t, err)
	require.True(t, ran)
}
