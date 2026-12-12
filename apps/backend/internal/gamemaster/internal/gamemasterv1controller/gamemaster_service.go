package gamemasterv1controller

import (
	"net/http"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1/gamemasterv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_season_replay_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_season_totals_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_turn_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/moves_handler"
)

type GamemasterService struct {
	moves_handler.MovesHandler
	get_turn_handler.GetTurnHandler
	listen_for_events_handler.ListenForEventsHandler
	get_season_totals_handler.GetSeasonTotalsHandler
	get_season_replay_handler.GetSeasonReplayHandler
}

var _ gamemasterv1connect.GamemasterServiceHandler = GamemasterService{}

// NewGamemasterServiceHandler is the generated handler, but for GetSeasonReplay, which its own handler serves.
func NewGamemasterServiceHandler(service GamemasterService, options ...connect.HandlerOption) (string, http.Handler) {
	path, generated := gamemasterv1connect.NewGamemasterServiceHandler(service, options...)
	routes := http.NewServeMux()
	routes.Handle(path, generated)
	routes.Handle(gamemasterv1connect.GamemasterServiceGetSeasonReplayProcedure, service.GetSeasonReplayHandler)
	return path, routes
}
