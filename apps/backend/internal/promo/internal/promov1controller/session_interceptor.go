package promov1controller

import (
	"errors"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1/promov1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ErrNoSession = errors.New("the email service requires a session; call auth.v1.AuthService/CreateSession first")

// GetEmails and SetEmails read and write the caller's own state alone, so any token auth minted names it. StopEmails
// and ResumeEmails take none: the key is the proof.
func NewSessionInterceptor(verifier cpconnect.SessionVerifier, clock cptime.Clock, registerer prometheus.Registerer) connect.Interceptor {
	checks := promauto.With(registerer).NewCounterVec(prometheus.CounterOpts{
		Name: "promo_session_checks",
		Help: "Email service calls by the verdict on the session token they carried",
	}, []string{"verdict"})
	return cpconnect.NewSessionInterceptor(
		verifier,
		clock,
		ErrNoSession,
		func(verdict cpconnect.SessionVerdict) { checks.WithLabelValues(string(verdict)).Inc() },
		cpconnect.Identified(promov1connect.EmailServiceGetEmailsProcedure),
		cpconnect.Identified(promov1connect.EmailServiceSetEmailsProcedure),
	)
}
