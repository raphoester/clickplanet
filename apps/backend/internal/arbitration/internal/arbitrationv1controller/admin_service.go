package arbitrationv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1/arbitrationv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/erase_decision_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_decision_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_decision_picture_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/list_decisions_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/list_tasks_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/mark_decision_wrong_handler"
)

type AdminService struct {
	mark_decision_wrong_handler.MarkDecisionWrongHandler
	list_tasks_handler.ListTasksHandler
	list_decisions_handler.ListDecisionsHandler
	get_decision_handler.GetDecisionHandler
	get_decision_picture_handler.GetDecisionPictureHandler
	erase_decision_handler.EraseDecisionHandler
}

var _ arbitrationv1connect.AdminServiceHandler = AdminService{}
