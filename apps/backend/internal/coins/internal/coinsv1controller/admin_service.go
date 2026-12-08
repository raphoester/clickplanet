package coinsv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1/coinsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/adjust_coins_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_coins_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/save_rules_handler"
)

type AdminService struct {
	get_rules_handler.GetRulesHandler
	save_rules_handler.SaveRulesHandler
	get_coins_handler.GetCoinsHandler
	adjust_coins_handler.AdjustCoinsHandler
}

var _ coinsv1connect.AdminServiceHandler = AdminService{}
