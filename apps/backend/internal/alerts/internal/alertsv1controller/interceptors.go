package alertsv1controller

import (
	"errors"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/alerts/v1/alertsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ErrNoSession = errors.New("the alerts service requires a session; call auth.v1.AuthService/CreateSession first")

// It reads nothing but its caller's own link, and writes nothing but its caller's own browsers and taps.
func NewSessionInterceptor(verifier cpconnect.SessionVerifier, clock cptime.Clock, registerer prometheus.Registerer) connect.Interceptor {
	checks := promauto.With(registerer).NewCounterVec(prometheus.CounterOpts{
		Name: "alerts_session_checks",
		Help: "Alerts service calls by the verdict on the session token they carried",
	}, []string{"verdict"})

	return cpconnect.NewSessionInterceptor(
		verifier,
		clock,
		ErrNoSession,
		func(verdict cpconnect.SessionVerdict) { checks.WithLabelValues(string(verdict)).Inc() },
		cpconnect.Identified(alertsv1connect.AlertsServiceGetDiscordLinkProcedure),
		cpconnect.Identified(alertsv1connect.AlertsServiceGetPushOfferProcedure),
		cpconnect.Identified(alertsv1connect.AlertsServiceSubscribePushProcedure),
		cpconnect.Identified(alertsv1connect.AlertsServiceUnsubscribePushProcedure),
		cpconnect.Identified(alertsv1connect.AlertsServiceOpenPushAlertProcedure),
	)
}
