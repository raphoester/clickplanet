package matchesv1controller

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	matchesv1 "github.com/raphoester/countryclicker-backend/generated/proto/matches/v1"
	"github.com/raphoester/countryclicker-backend/generated/proto/matches/v1/matchesv1connect"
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
		return connect.NewResponse(&matchesv1.ListRoomsResponse{}), nil
	})

	req := fakeRequest{spec: connect.Spec{Procedure: procedure}}
	_, err := interceptor.WrapUnary(next)(ctx, req)

	return handlerRan, err
}

var roomCalls = []string{
	matchesv1connect.MatchServicePlayProcedure,
	matchesv1connect.MatchServiceJoinRoomProcedure,
	matchesv1connect.MatchServiceListRoomsProcedure,
	matchesv1connect.MatchServiceChangeSettingsProcedure,
}

func TestRateLimitInterceptor(t *testing.T) {
	t.Run("lets an allowed call through", func(t *testing.T) {
		for _, procedure := range roomCalls {
			ran, err := run(t.Context(), NewRateLimitInterceptor(&fakeLimiter{allow: true}), procedure)

			require.NoError(t, err, procedure)
			require.True(t, ran, procedure)
		}
	})

	t.Run("refuses a call to the rooms over the limit without reaching them", func(t *testing.T) {
		for _, procedure := range roomCalls {
			ran, err := run(t.Context(), NewRateLimitInterceptor(&fakeLimiter{allow: false}), procedure)

			require.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err), procedure)
			require.ErrorIs(t, err, ErrTooManyRoomCalls, procedure)
			require.False(t, ran, procedure)
		}
	})

	t.Run("spends one bucket of the caller's scope for all four", func(t *testing.T) {
		limiter := &fakeLimiter{allow: true}
		ctx := cpctx.AddIPToContext(t.Context(), "1.2.3.4")

		for _, procedure := range roomCalls {
			_, err := run(ctx, NewRateLimitInterceptor(limiter), procedure)
			require.NoError(t, err)
		}

		require.Equal(t, []string{"1.2.3.4", "1.2.3.4", "1.2.3.4", "1.2.3.4"}, limiter.keys)
	})

	t.Run("leaves the clicks to the click limiter", func(t *testing.T) {
		limiter := &fakeLimiter{allow: false}

		ran, err := run(t.Context(), NewRateLimitInterceptor(limiter), matchesv1connect.MatchServiceClickProcedure)

		require.NoError(t, err)
		require.True(t, ran)
		require.Empty(t, limiter.keys)
	})
}

func TestClickRateLimitInterceptor(t *testing.T) {
	t.Run("lets an allowed click through", func(t *testing.T) {
		ran, err := run(t.Context(), NewClickRateLimitInterceptor(&fakeLimiter{allow: true}),
			matchesv1connect.MatchServiceClickProcedure)

		require.NoError(t, err)
		require.True(t, ran)
	})

	t.Run("refuses a click over its own limit without reaching the match", func(t *testing.T) {
		ran, err := run(t.Context(), NewClickRateLimitInterceptor(&fakeLimiter{allow: false}),
			matchesv1connect.MatchServiceClickProcedure)

		require.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
		require.ErrorIs(t, err, ErrTooManyClicks)
		require.False(t, ran)
	})

	t.Run("keys on the caller's scope", func(t *testing.T) {
		limiter := &fakeLimiter{allow: true}
		ctx := cpctx.AddIPToContext(t.Context(), "2001:db8:1:2:3:4:5:6")

		_, err := run(ctx, NewClickRateLimitInterceptor(limiter), matchesv1connect.MatchServiceClickProcedure)

		require.NoError(t, err)
		require.Equal(t, []string{"2001:db8:1:2::/64"}, limiter.keys)
	})

	t.Run("leaves the rooms to their limiter", func(t *testing.T) {
		limiter := &fakeLimiter{allow: false}

		for _, procedure := range roomCalls {
			ran, err := run(t.Context(), NewClickRateLimitInterceptor(limiter), procedure)

			require.NoError(t, err, procedure)
			require.True(t, ran, procedure)
		}
		require.Empty(t, limiter.keys)
	})
}
