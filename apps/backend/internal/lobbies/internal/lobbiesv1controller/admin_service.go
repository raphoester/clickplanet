package lobbiesv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1/lobbiesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/cancel_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/list_battles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/save_rules_handler"
)

type AdminService struct {
	get_rules_handler.GetRulesHandler
	save_rules_handler.SaveRulesHandler
	list_battles_handler.ListBattlesHandler
	cancel_lobby_handler.CancelLobbyHandler
}

var _ lobbiesv1connect.AdminServiceHandler = AdminService{}
