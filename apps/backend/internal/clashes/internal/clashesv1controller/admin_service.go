package clashesv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/cancel_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/list_clashes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/save_rules_handler"
)

type AdminService struct {
	get_rules_handler.GetRulesHandler
	save_rules_handler.SaveRulesHandler
	list_clashes_handler.ListClashesHandler
	cancel_clash_handler.CancelClashHandler
}

var _ clashesv1connect.AdminServiceHandler = AdminService{}
