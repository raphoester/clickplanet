package clashesv1controller

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
)

var errPlayPaused = errors.New("clashes are paused during Battles and map freezes")

type Allegiances interface {
	CountryOf(context.Context, clash.AccountID) (clash.Country, error)
}

func NewPauseGate(playPaused func(context.Context) (bool, error), flags Allegiances) connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			procedure := req.Spec().Procedure
			switch procedure {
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
				// Create and join already resolve the caller's flag. Check
				// remaining lobby actions too, including from an old tab.
				// Leaving and reading past results always remain available.
				if procedure != clashesv1connect.ClashServiceCreateClashProcedure && procedure != clashesv1connect.ClashServiceJoinClashProcedure {
					account, err := caller.PlayerOf(ctx)
					if err != nil {
						return nil, err //nolint:wrapcheck // preserve the caller's Connect refusal.
					}
					country, err := flags.CountryOf(ctx, account)
					if err != nil {
						return nil, connect.NewError(connect.CodeUnavailable, err)
					}
					if country == "" {
						return nil, clashmessage.ToConnect(clash.ErrNoFlag)
					}
				}
			}
			return next(ctx, req)
		}
	})
}
