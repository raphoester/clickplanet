package clashesv1controller

import (
	"errors"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ErrNoSession = errors.New("the clash service requires a session; call auth.v1.AuthService/CreateSession first")

func NewSessionInterceptor(verifier cpconnect.SessionVerifier, clock cptime.Clock, registerer prometheus.Registerer) connect.Interceptor {
	checks := promauto.With(registerer).NewCounterVec(prometheus.CounterOpts{
		Name: "clashes_session_checks",
		Help: "Clash service calls by the verdict on the session token they carried",
	}, []string{"verdict"})

	return cpconnect.NewSessionInterceptor(
		verifier,
		clock,
		ErrNoSession,
		func(verdict cpconnect.SessionVerdict) { checks.WithLabelValues(string(verdict)).Inc() },
		cpconnect.Identified(clashesv1connect.ClashServiceGetMyClashProcedure),
		cpconnect.Identified(clashesv1connect.ClashServiceListMyEndedClashesProcedure),
		cpconnect.Identified(clashesv1connect.ClashServiceMarkResultSeenProcedure),
		cpconnect.Identified(clashesv1connect.ClashServiceGetMyAllowanceProcedure),
		cpconnect.Identified(clashesv1connect.ClashServiceCreateClashProcedure),
		cpconnect.Identified(clashesv1connect.ClashServiceJoinClashProcedure),
		cpconnect.Identified(clashesv1connect.ClashServiceLeaveClashProcedure),
		cpconnect.Identified(clashesv1connect.ClashServiceSetBetProcedure),
		cpconnect.Identified(clashesv1connect.ClashServiceMarkReadyProcedure),
		cpconnect.Identified(clashesv1connect.ClashServiceKickPlayerProcedure),
		cpconnect.Identified(clashesv1connect.ClashServiceLockClashProcedure),
		cpconnect.Identified(clashesv1connect.ClashServiceChangeClashProcedure),
	)
}
