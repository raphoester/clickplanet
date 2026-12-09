package cpconnect

import (
	"context"
	"slices"

	"connectrpc.com/connect"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpctx"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
)

type Limiter interface {
	Take(key string) (bool, cpratelimit.State)
}

// NewRateLimitInterceptor is ClickPlanet's: a call to one of the procedures spends a token of its caller's scope, and
// is ResourceExhausted with refusal when it has none, before its message is decoded.
func NewRateLimitInterceptor(limiter Limiter, refusal error, procedures ...string) connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if !slices.Contains(procedures, req.Spec().Procedure) {
				return next(ctx, req)
			}

			if allowed, _ := limiter.Take(cpctx.RateLimitKey(ctx)); !allowed {
				return nil, connect.NewError(connect.CodeResourceExhausted, refusal)
			}

			return next(ctx, req)
		}
	})
}
