package clashesv1controller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
)

var errPlayPaused = errors.New("clashes are paused during Battles and map freezes")

func NewPauseGate(playPaused func(context.Context) (bool, error)) connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			switch req.Spec().Procedure {
			case clashesv1connect.ClashServiceCreateClashProcedure,
				clashesv1connect.ClashServiceJoinClashProcedure,
				clashesv1connect.ClashServiceSetBetProcedure,
				clashesv1connect.ClashServiceMarkReadyProcedure,
				clashesv1connect.ClashServiceKickPlayerProcedure,
				clashesv1connect.ClashServiceLockClashProcedure,
				clashesv1connect.ClashServiceChangeClashProcedure:
				paused, err := playPaused(ctx)
				if err != nil {
					return nil, connect.NewError(connect.CodeUnavailable, err)
				}
				if paused {
					return nil, connect.NewError(connect.CodeFailedPrecondition, errPlayPaused)
				}
			}
			return next(ctx, req)
		}
	})
}
