package bonusesv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1/bonusesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonusesv1controller/get_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonusesv1controller/get_rule_set_names_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonusesv1controller/get_unlocked_kinds_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonusesv1controller/keep_unlocks_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonusesv1controller/pay_level_up_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonusesv1controller/play_rule_set_handler"
)

type InternalService struct {
	play_rule_set_handler.PlayRuleSetHandler
	get_rule_set_names_handler.GetRuleSetNamesHandler
	get_rule_set_handler.GetRuleSetHandler
	get_unlocked_kinds_handler.GetUnlockedKindsHandler
	keep_unlocks_handler.KeepUnlocksHandler
	pay_level_up_handler.PayLevelUpHandler
}

var _ bonusesv1connect.InternalServiceHandler = InternalService{}
