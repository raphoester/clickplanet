package progressionv1controller

import (
	"errors"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1/progressionv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ErrNoSession = errors.New("the progression service requires a session; call auth.v1.AuthService/CreateSession first")

func NewSessionInterceptor(verifier cpconnect.SessionVerifier, clock cptime.Clock, registerer prometheus.Registerer) connect.Interceptor {
	checks := promauto.With(registerer).NewCounterVec(prometheus.CounterOpts{
		Name: "progression_session_checks",
		Help: "Progression service calls by the verdict on the session token they carried",
	}, []string{"verdict"})

	return cpconnect.NewSessionInterceptor(
		verifier,
		clock,
		ErrNoSession,
		func(verdict cpconnect.SessionVerdict) { checks.WithLabelValues(string(verdict)).Inc() },
		cpconnect.Identified(progressionv1connect.ProgressionServiceGetTitlesProcedure),
		cpconnect.Attested(progressionv1connect.ProgressionServiceWearTitleProcedure),
		cpconnect.Identified(progressionv1connect.ProgressionServiceGetTakesByCountryProcedure),
		cpconnect.Identified(progressionv1connect.ProgressionServiceGetLevelProcedure),
		cpconnect.Identified(progressionv1connect.ProgressionServiceGetStatsProcedure),
	)
}

func NewStreamSessionReader(verifier cpconnect.SessionVerifier, clock cptime.Clock) connect.Interceptor {
	return cpconnect.NewSessionReaderInterceptor(verifier, clock,
		cpconnect.Identified(progressionv1connect.ProgressionServiceListenForEventsProcedure))
}
