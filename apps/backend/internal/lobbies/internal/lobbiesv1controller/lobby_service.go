package lobbiesv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1/lobbiesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/create_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/get_lobby_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/get_my_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/join_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/kick_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/leave_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/list_lobbies_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lock_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/mark_ready_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/set_bet_handler"
)

type LobbyService struct {
	get_lobby_rules_handler.GetLobbyRulesHandler
	list_lobbies_handler.ListLobbiesHandler
	get_my_lobby_handler.GetMyLobbyHandler
	create_lobby_handler.CreateLobbyHandler
	join_lobby_handler.JoinLobbyHandler
	leave_lobby_handler.LeaveLobbyHandler
	set_bet_handler.SetBetHandler
	mark_ready_handler.MarkReadyHandler
	kick_player_handler.KickPlayerHandler
	lock_lobby_handler.LockLobbyHandler
	listen_for_events_handler.ListenForEventsHandler
}

var _ lobbiesv1connect.LobbyServiceHandler = LobbyService{}
