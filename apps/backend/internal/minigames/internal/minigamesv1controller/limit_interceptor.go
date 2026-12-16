package minigamesv1controller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpipscope"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

var (
	ErrTooManyInputs  = errors.New("too many calls with a plane's commands in a second")
	ErrTooManySeats   = errors.New("too many seats taken and left in a second")
	ErrTooManyWatches = errors.New("too many matches opened to watch in a second")
)

type Limiter interface {
	TakeAll(n float64, keys ...cpratelimit.Key) (bool, []cpratelimit.State)
}

type limit struct {
	limiter Limiter
	refusal error
}

type limitInterceptor struct {
	unary   map[string]limit
	watches Limiter
}

func NewLimitInterceptor(inputs Limiter, seats Limiter, watches Limiter) connect.Interceptor {
	return limitInterceptor{
		unary: map[string]limit{
			minigamesv1connect.MinigameServiceSendInputsProcedure:       {limiter: inputs, refusal: ErrTooManyInputs},
			minigamesv1connect.MinigameServiceSendLoopInputsProcedure:   {limiter: inputs, refusal: ErrTooManyInputs},
			minigamesv1connect.MinigameServiceSendFlagInputsProcedure:   {limiter: inputs, refusal: ErrTooManyInputs},
			minigamesv1connect.MinigameServiceJoinPracticeProcedure:     {limiter: seats, refusal: ErrTooManySeats},
			minigamesv1connect.MinigameServiceLeavePracticeProcedure:    {limiter: seats, refusal: ErrTooManySeats},
			minigamesv1connect.MinigameServiceReportMatchStatsProcedure: {limiter: seats, refusal: ErrTooManySeats},
		},
		watches: watches,
	}
}

func (l limitInterceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		found, ok := l.unary[req.Spec().Procedure]
		account := cpctx.GetAccount(ctx)
		if !ok || account == "" {
			return next(ctx, req)
		}
		if allowed, _ := found.limiter.TakeAll(1, cpratelimit.Key{Name: "account:" + account}); !allowed {
			return nil, connect.NewError(connect.CodeResourceExhausted, found.refusal)
		}
		return next(ctx, req)
	}
}

func (l limitInterceptor) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

func (l limitInterceptor) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		if conn.Spec().Procedure != minigamesv1connect.MinigameServiceWatchMatchProcedure {
			return next(ctx, conn)
		}
		keys := []cpratelimit.Key{{Name: "scope:" + cpipscope.Of(cpctx.GetSourceIP(ctx))}}
		if account := cpctx.GetAccount(ctx); account != "" {
			keys = append(keys, cpratelimit.Key{Name: "account:" + account})
		}
		if allowed, _ := l.watches.TakeAll(1, keys...); !allowed {
			return connect.NewError(connect.CodeResourceExhausted, ErrTooManyWatches)
		}
		return next(ctx, conn)
	}
}
