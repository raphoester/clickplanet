package flagmissionsv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1/flagmissionsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/list_flag_days_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/save_rules_handler"
)

type AdminService struct {
	list_flag_days_handler.ListFlagDaysHandler
	get_rules_handler.GetRulesHandler
	save_rules_handler.SaveRulesHandler
}

var _ flagmissionsv1connect.AdminServiceHandler = AdminService{}
