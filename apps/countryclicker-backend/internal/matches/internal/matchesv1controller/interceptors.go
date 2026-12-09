package matchesv1controller

import (
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/countryclicker-backend/generated/proto/matches/v1/matchesv1connect"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
)

var (
	ErrTooManyRoomCalls = errors.New("too many calls to the rooms")
	ErrTooManyClicks    = errors.New("too many clicks")
)

func NewRateLimitInterceptor(limiter cpconnect.Limiter) connect.Interceptor {
	return cpconnect.NewRateLimitInterceptor(
		limiter, ErrTooManyRoomCalls,
		matchesv1connect.MatchServicePlayProcedure,
		matchesv1connect.MatchServiceJoinRoomProcedure,
		matchesv1connect.MatchServiceListRoomsProcedure,
		matchesv1connect.MatchServiceChangeSettingsProcedure,
	)
}

func NewClickRateLimitInterceptor(limiter cpconnect.Limiter) connect.Interceptor {
	return cpconnect.NewRateLimitInterceptor(limiter, ErrTooManyClicks, matchesv1connect.MatchServiceClickProcedure)
}
