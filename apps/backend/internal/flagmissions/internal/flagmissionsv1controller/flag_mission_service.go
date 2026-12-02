package flagmissionsv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1/flagmissionsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/get_flag_mission_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/listen_for_events_handler"
)

type FlagMissionService struct {
	get_flag_mission_handler.GetFlagMissionHandler
	listen_for_events_handler.ListenForEventsHandler
}

var _ flagmissionsv1connect.FlagMissionServiceHandler = FlagMissionService{}
