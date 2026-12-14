package minigamesv1controller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

var (
	ErrTooManyInputs = errors.New("too many calls with a plane's commands in a second")
	ErrTooManySeats  = errors.New("too many seats taken and left in a second")
)

type Limiter interface {
	TakeAll(n float64, keys ...cpratelimit.Key) (bool, []cpratelimit.State)
}

type limit struct {
	limiter Limiter
	refusal error
}

func NewLimitInterceptor(inputs Limiter, seats Limiter) connect.Interceptor {
	limits := map[string]limit{
		minigamesv1connect.MinigameServiceSendInputsProcedure:    {limiter: inputs, refusal: ErrTooManyInputs},
		minigamesv1connect.MinigameServiceJoinPracticeProcedure:  {limiter: seats, refusal: ErrTooManySeats},
		minigamesv1connect.MinigameServiceLeavePracticeProcedure: {limiter: seats, refusal: ErrTooManySeats},
	}
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			found, ok := limits[req.Spec().Procedure]
			account := cpctx.GetAccount(ctx)
			if !ok || account == "" {
				return next(ctx, req)
			}
			if allowed, _ := found.limiter.TakeAll(1, cpratelimit.Key{Name: "account:" + account}); !allowed {
				return nil, connect.NewError(connect.CodeResourceExhausted, found.refusal)
			}
			return next(ctx, req)
		}
	})
}
