package antibotv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1/antibotv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/backfill_decision_ids_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/ban_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/freeze_cheating_reports_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_cheating_case_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/inspect_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/list_bans_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/save_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/unban_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/warn_player_handler"
)

type AdminService struct {
	backfill_decision_ids_handler.BackfillHandler
	ban_player_handler.BanPlayerHandler
	unban_player_handler.UnbanPlayerHandler
	list_bans_handler.ListBansHandler
	warn_player_handler.WarnPlayerHandler
	inspect_player_handler.InspectPlayerHandler
	get_rules_handler.GetRulesHandler
	save_rule_set_handler.SaveRuleSetHandler
	get_cheating_case_handler.GetCheatingCaseHandler
	freeze_cheating_reports_handler.FreezeCheatingReportsHandler
}

var _ antibotv1connect.AdminServiceHandler = AdminService{}
