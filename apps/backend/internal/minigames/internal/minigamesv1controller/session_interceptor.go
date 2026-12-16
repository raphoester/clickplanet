package minigamesv1controller

import (
	"errors"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ErrNoSession = errors.New("the minigame service requires a session; call auth.v1.AuthService/CreateSession first")

func NewSessionInterceptor(verifier cpconnect.SessionVerifier, clock cptime.Clock, registerer prometheus.Registerer) connect.Interceptor {
	checks := promauto.With(registerer).NewCounterVec(prometheus.CounterOpts{
		Name: "minigames_session_checks",
		Help: "Minigame service calls by the verdict on the session token they carried",
	}, []string{"verdict"})

	return cpconnect.NewSessionInterceptor(
		verifier,
		clock,
		ErrNoSession,
		func(verdict cpconnect.SessionVerdict) { checks.WithLabelValues(string(verdict)).Inc() },
		cpconnect.Identified(minigamesv1connect.MinigameServiceJoinPracticeProcedure),
		cpconnect.Identified(minigamesv1connect.MinigameServiceLeavePracticeProcedure),
		cpconnect.Identified(minigamesv1connect.MinigameServiceSendInputsProcedure),
		cpconnect.Identified(minigamesv1connect.MinigameServiceSendLoopInputsProcedure),
		cpconnect.Identified(minigamesv1connect.MinigameServiceSendFlagInputsProcedure),
		cpconnect.Identified(minigamesv1connect.MinigameServiceReportMatchStatsProcedure),
	)
}

func NewStreamSessionReader(verifier cpconnect.SessionVerifier, clock cptime.Clock) connect.Interceptor {
	return cpconnect.NewSessionReaderInterceptor(verifier, clock,
		cpconnect.Identified(minigamesv1connect.MinigameServiceListenForEventsProcedure),
		cpconnect.Identified(minigamesv1connect.MinigameServiceWatchMatchProcedure))
}
