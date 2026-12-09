package chatv1controller_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	chatv1 "github.com/raphoester/countryclicker-backend/generated/proto/chat/v1"
	"github.com/raphoester/countryclicker-backend/generated/proto/chat/v1/chatv1connect"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/chatv1controller"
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
		return connect.NewResponse(&chatv1.SendMessageResponse{}), nil
	})

	_, err := interceptor.WrapUnary(next)(ctx, fakeRequest{spec: connect.Spec{Procedure: procedure}})

	return handlerRan, err
}

func TestEachLimiterRefusesItsOwnCallAndNoOther(t *testing.T) {
	procedures := []string{
		chatv1connect.ChatServiceSendMessageProcedure,
		chatv1connect.ChatServiceReportMessageProcedure,
		chatv1connect.ChatServiceGetHistoryProcedure,
	}
	for own, interceptor := range map[string]func(*fakeLimiter) connect.Interceptor{
		chatv1connect.ChatServiceSendMessageProcedure: func(l *fakeLimiter) connect.Interceptor {
			return chatv1controller.NewRateLimitInterceptor(l)
		},
		chatv1connect.ChatServiceReportMessageProcedure: func(l *fakeLimiter) connect.Interceptor {
			return chatv1controller.NewReportRateLimitInterceptor(l)
		},
		chatv1connect.ChatServiceGetHistoryProcedure: func(l *fakeLimiter) connect.Interceptor {
			return chatv1controller.NewHistoryRateLimitInterceptor(l)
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
	ran, err := run(t.Context(), chatv1controller.NewReportRateLimitInterceptor(&fakeLimiter{allow: true}),
		chatv1connect.ChatServiceReportMessageProcedure)

	require.NoError(t, err)
	require.True(t, ran)
}
