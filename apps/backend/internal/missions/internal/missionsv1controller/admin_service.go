package missionsv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1/missionsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missionsv1controller/get_mission_totals_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missionsv1controller/retell_missions_done_handler"
)

type AdminService struct {
	get_mission_totals_handler.GetMissionTotalsHandler
	retell_missions_done_handler.RetellMissionsDoneHandler
}

var _ missionsv1connect.AdminServiceHandler = AdminService{}
