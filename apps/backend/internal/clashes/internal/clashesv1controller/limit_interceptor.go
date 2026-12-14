package clashesv1controller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

var ErrTooManyCalls = errors.New("too many clash calls; wait a moment")

type Limiter interface {
	TakeAll(n float64, keys ...cpratelimit.Key) (bool, []cpratelimit.State)
}

var limited = map[string]bool{
	clashesv1connect.ClashServiceCreateClashProcedure:    true,
	clashesv1connect.ClashServiceJoinClashProcedure:      true,
	clashesv1connect.ClashServiceLeaveClashProcedure:     true,
	clashesv1connect.ClashServiceSetBetProcedure:         true,
	clashesv1connect.ClashServiceMarkReadyProcedure:      true,
	clashesv1connect.ClashServiceKickPlayerProcedure:     true,
	clashesv1connect.ClashServiceLockClashProcedure:      true,
	clashesv1connect.ClashServiceMarkResultSeenProcedure: true,
}

// Every call that changes a clash, for the account and for its address together: each one is room in the bucket.
// Copied from flagsv1controller.NewUploadLimitInterceptor. Inside the session check.
func NewLimitInterceptor(limiter Limiter) connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if !limited[req.Spec().Procedure] {
				return next(ctx, req)
			}
			keys := []cpratelimit.Key{{Name: "scope:" + cpctx.RateLimitKey(ctx)}}
			if account := cpctx.GetAccount(ctx); account != "" {
				keys = append(keys, cpratelimit.Key{Name: "account:" + account})
			}
			if allowed, _ := limiter.TakeAll(1, keys...); !allowed {
				return nil, clashmessage.Refused(connect.CodeResourceExhausted, ErrTooManyCalls,
					clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_TOO_FAST)
			}
			return next(ctx, req)
		}
	})
}
