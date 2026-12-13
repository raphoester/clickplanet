package lobbiesv1controller

import (
	"errors"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1/lobbiesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ErrNoSession = errors.New("the lobby service requires a session; call auth.v1.AuthService/CreateSession first")

func NewSessionInterceptor(verifier cpconnect.SessionVerifier, clock cptime.Clock, registerer prometheus.Registerer) connect.Interceptor {
	checks := promauto.With(registerer).NewCounterVec(prometheus.CounterOpts{
		Name: "lobbies_session_checks",
		Help: "Lobby service calls by the verdict on the session token they carried",
	}, []string{"verdict"})

	return cpconnect.NewSessionInterceptor(
		verifier,
		clock,
		ErrNoSession,
		func(verdict cpconnect.SessionVerdict) { checks.WithLabelValues(string(verdict)).Inc() },
		cpconnect.Identified(lobbiesv1connect.LobbyServiceGetMyLobbyProcedure),
		cpconnect.Identified(lobbiesv1connect.LobbyServiceCreateLobbyProcedure),
		cpconnect.Identified(lobbiesv1connect.LobbyServiceJoinLobbyProcedure),
		cpconnect.Identified(lobbiesv1connect.LobbyServiceLeaveLobbyProcedure),
		cpconnect.Identified(lobbiesv1connect.LobbyServiceSetBetProcedure),
		cpconnect.Identified(lobbiesv1connect.LobbyServiceMarkReadyProcedure),
		cpconnect.Identified(lobbiesv1connect.LobbyServiceKickPlayerProcedure),
		cpconnect.Identified(lobbiesv1connect.LobbyServiceLockLobbyProcedure),
	)
}
