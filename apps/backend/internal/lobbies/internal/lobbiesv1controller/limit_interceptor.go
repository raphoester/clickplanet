package lobbiesv1controller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1/lobbiesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

var ErrTooManyCalls = errors.New("too many lobby calls; wait a moment")

type Limiter interface {
	TakeAll(n float64, keys ...cpratelimit.Key) (bool, []cpratelimit.State)
}

var limited = map[string]bool{
	lobbiesv1connect.LobbyServiceCreateLobbyProcedure: true,
	lobbiesv1connect.LobbyServiceJoinLobbyProcedure:   true,
	lobbiesv1connect.LobbyServiceLeaveLobbyProcedure:  true,
	lobbiesv1connect.LobbyServiceSetBetProcedure:      true,
	lobbiesv1connect.LobbyServiceMarkReadyProcedure:   true,
	lobbiesv1connect.LobbyServiceKickPlayerProcedure:  true,
	lobbiesv1connect.LobbyServiceLockLobbyProcedure:   true,
}

// Every call that changes a lobby, for the account and for its address together: each one is room in the bucket.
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
				return nil, connect.NewError(connect.CodeResourceExhausted, ErrTooManyCalls)
			}
			return next(ctx, req)
		}
	})
}
