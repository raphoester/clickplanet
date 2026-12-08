package missionsv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1/missionsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missionsv1controller/get_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missionsv1controller/get_rule_set_names_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missionsv1controller/play_rule_set_handler"
)

type InternalService struct {
	play_rule_set_handler.PlayRuleSetHandler
	get_rule_set_names_handler.GetRuleSetNamesHandler
	get_rule_set_handler.GetRuleSetHandler
}

var _ missionsv1connect.InternalServiceHandler = InternalService{}
