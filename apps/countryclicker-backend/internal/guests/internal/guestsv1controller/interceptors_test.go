package guestsv1controller

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	guestsv1 "github.com/raphoester/countryclicker-backend/generated/proto/guests/v1"
	"github.com/raphoester/countryclicker-backend/generated/proto/guests/v1/guestsv1connect"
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
		return connect.NewResponse(&guestsv1.CreateGuestResponse{}), nil
	})

	req := fakeRequest{spec: connect.Spec{Procedure: procedure}}
	_, err := interceptor.WrapUnary(next)(ctx, req)

	return handlerRan, err
}

func TestRateLimitInterceptor(t *testing.T) {
	limited := []string{
		guestsv1connect.GuestServiceCreateGuestProcedure,
		guestsv1connect.GuestServiceSetNameProcedure,
	}

	t.Run("lets an allowed call through", func(t *testing.T) {
		for _, procedure := range limited {
			ran, err := run(t.Context(), NewRateLimitInterceptor(&fakeLimiter{allow: true}), procedure)

			require.NoError(t, err, procedure)
			require.True(t, ran, procedure)
		}
	})

	t.Run("refuses a new guest and a new name over the limit without reaching the store", func(t *testing.T) {
		for _, procedure := range limited {
			ran, err := run(t.Context(), NewRateLimitInterceptor(&fakeLimiter{allow: false}), procedure)

			require.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err), procedure)
			require.ErrorIs(t, err, ErrTooManyGuests, procedure)
			require.False(t, ran, procedure)
		}
	})

	t.Run("spends one bucket of the caller's scope for both", func(t *testing.T) {
		limiter := &fakeLimiter{allow: true}
		ctx := cpctx.AddIPToContext(t.Context(), "2001:db8:1:2:3:4:5:6")

		for _, procedure := range limited {
			_, err := run(ctx, NewRateLimitInterceptor(limiter), procedure)
			require.NoError(t, err)
		}

		require.Equal(t, []string{"2001:db8:1:2::/64", "2001:db8:1:2::/64"}, limiter.keys)
	})

	t.Run("does not throttle the read every page load makes", func(t *testing.T) {
		limiter := &fakeLimiter{allow: false}

		ran, err := run(t.Context(), NewRateLimitInterceptor(limiter), guestsv1connect.GuestServiceGetGuestProcedure)

		require.NoError(t, err)
		require.True(t, ran)
		require.Empty(t, limiter.keys)
	})
}
