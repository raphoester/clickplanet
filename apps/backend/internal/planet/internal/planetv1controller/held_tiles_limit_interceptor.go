package planetv1controller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

var ErrTooManyHeldTilesReads = errors.New("too many reads of the tiles a bet would stake")

type HeldTilesLimiter interface {
	TakeAll(n float64, keys ...cpratelimit.Key) (bool, []cpratelimit.State)
}

func NewHeldTilesLimitInterceptor(limiter HeldTilesLimiter) connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if req.Spec().Procedure != planetv1connect.ClickServiceGetHeldTilesProcedure {
				return next(ctx, req)
			}
			account := cpctx.GetAccount(ctx)
			if account == "" {
				return next(ctx, req)
			}
			if allowed, _ := limiter.TakeAll(1, cpratelimit.Key{Name: "account:" + account}); !allowed {
				return nil, connect.NewError(connect.CodeResourceExhausted, ErrTooManyHeldTilesReads)
			}
			return next(ctx, req)
		}
	})
}
