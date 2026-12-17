package clashesv1controller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
)

var errBattleActive = errors.New("clashes are paused while a Battle is in progress")

func NewBattleGate(battleActive func(context.Context) (bool, error)) connect.Interceptor {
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
				active, err := battleActive(ctx)
				if err != nil {
					return nil, connect.NewError(connect.CodeUnavailable, err)
				}
				if active {
					return nil, connect.NewError(connect.CodeFailedPrecondition, errBattleActive)
				}
			}
			return next(ctx, req)
		}
	})
}
